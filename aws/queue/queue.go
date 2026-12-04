// Package queue sends and consumes messages using a named queue.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
)

const maxMessageBytes = 256 * 1024

// Config binds a client to one queue name.
type Config struct {
	Name            string `json:"name" mapstructure:"name"`
	MaxMessageBytes int    `json:"max_message_bytes" mapstructure:"max_message_bytes"`
}

// ConfigError reports a rejected setting.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "aws/queue: " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return core.ErrInvalidInput }

// DefaultConfig provides the conservative message size limit.
func DefaultConfig() Config { return Config{MaxMessageBytes: maxMessageBytes} }

// Validate accepts an explicit queue name and a supported message size.
func (c Config) Validate() error {
	name := strings.TrimSuffix(c.Name, ".fifo")
	if len(c.Name) > 80 || name == "" || strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_'
	}) {
		return &ConfigError{"Name", "must be an SQS queue name"}
	}
	if c.MaxMessageBytes < 0 || c.MaxMessageBytes > maxMessageBytes {
		return &ConfigError{"MaxMessageBytes", "must be between 0 and 262144"}
	}
	return nil
}

// Admission reserves worker capacity before receiving a message.
type Admission interface {
	Acquire(context.Context, int64) (release func(), err error)
}

// Dependencies contains optional admission and middleware supplied by the application.
type Dependencies struct {
	Admission      Admission
	InjectHeaders  func(context.Context, map[string]string) map[string]string
	ExtractHeaders func(context.Context, map[string]string) context.Context

	// Wrap may call the operation more than once only when safe for the named operation.
	Wrap func(operation string, call func(context.Context) error) func(context.Context) error
}

// Queue is the neutral port for sending and receiving messages.
type Queue interface {
	Send(context.Context, []byte, map[string]string) (string, error)
	Consume(context.Context, func(context.Context, Message[[]byte]) error, ConsumeOptions) error
}

// Message is a delivery independent of its transport.
type Message[T any] struct {
	ID           string
	Body         T
	Attributes   map[string]string
	ReceiveCount int
}

// Client sends and consumes at one resolved queue.
type Client struct {
	sdk     *sqs.Client
	cfg     Config
	deps    Dependencies
	session *core.Session
	region  string
	timeout time.Duration
	mu      sync.Mutex
	url     string
}

// New constructs a client. The queue URL is resolved on first use.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{"Session", "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxMessageBytes == 0 {
		cfg.MaxMessageBytes = DefaultConfig().MaxMessageBytes
	}
	return &Client{sdk: sqs.NewFromConfig(session.Raw()), cfg: cfg, deps: deps,
		session: session, region: session.Region(), timeout: session.Timeout()}, nil
}

// Raw returns the native client for operations beyond the Queue port.
func (c *Client) Raw() *sqs.Client { return c.sdk }

func (c *Client) call(ctx context.Context, operation string, f func(context.Context) error) error {
	_, err := core.Call(ctx, c.session, c.deps.Wrap, operation, c.cfg.Name, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, f(ctx)
	})
	return err
}

func (c *Client) queueURL(ctx context.Context) (string, error) {
	c.mu.Lock()
	cached := c.url
	c.mu.Unlock()
	if cached != "" {
		return cached, nil
	}
	var resolved string
	_, err := core.CallRead(ctx, c.session, c.deps.Wrap, "resolve queue", c.cfg.Name, func(ctx context.Context) (struct{}, error) {
		out, err := c.sdk.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String(c.cfg.Name)})
		if err == nil {
			resolved = aws.ToString(out.QueueUrl)
		}
		return struct{}{}, err
	})
	if err != nil {
		return "", err
	}
	if resolved == "" {
		return "", core.OperationError("resolve queue", c.cfg.Name, c.region, core.ErrNotFound)
	}
	c.mu.Lock()
	c.url = resolved
	c.mu.Unlock()
	return resolved, nil
}

func (c *Client) forget(url string, err error) {
	if errors.Is(err, core.ErrNotFound) {
		c.mu.Lock()
		if c.url == url {
			c.url = ""
		}
		c.mu.Unlock()
	}
}

// Send puts a message on a standard queue and returns its ID.
func (c *Client) Send(ctx context.Context, body []byte, attributes map[string]string) (string, error) {
	if ctx == nil {
		return "", &ConfigError{"Context", "is required"}
	}
	if strings.HasSuffix(c.cfg.Name, ".fifo") {
		return "", &ConfigError{"Name", "Send requires a standard queue"}
	}
	if c.deps.InjectHeaders != nil {
		attributes = c.deps.InjectHeaders(ctx, attributes)
	}
	values, _, err := c.messageAttributes(body, attributes)
	if err != nil {
		return "", err
	}
	url, err := c.queueURL(ctx)
	if err != nil {
		return "", err
	}
	var id string
	err = c.call(ctx, "send message", func(ctx context.Context) error {
		out, err := c.sdk.SendMessage(ctx, &sqs.SendMessageInput{QueueUrl: aws.String(url),
			MessageBody: aws.String(string(body)), MessageAttributes: values})
		if err == nil {
			id = aws.ToString(out.MessageId)
		}
		return err
	})
	c.forget(url, err)
	return id, err
}

// SendJSON serializes a Go value and sends it through the queue port.
func SendJSON[T any](ctx context.Context, q Queue, value T, attrs map[string]string) (string, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	return q.Send(ctx, body, attrs)
}

// ConsumeJSON decodes deliveries before invoking handler. Failed decoding leaves the delivery unacknowledged.
func ConsumeJSON[T any](ctx context.Context, q Queue, handler func(context.Context, Message[T]) error, opts ConsumeOptions) error {
	if handler == nil {
		return &ConfigError{"Handler", "is required"}
	}
	if err := opts.Envelope.Validate(); err != nil {
		return err
	}
	return q.Consume(ctx, func(ctx context.Context, message Message[[]byte]) error {
		decoded, err := DecodeJSON[T](message, opts.Envelope)
		if err != nil {
			return err
		}
		if client, ok := q.(*Client); ok && (opts.Envelope == EventBridge || opts.Envelope == SNS) && client.deps.ExtractHeaders != nil {
			ctx = client.deps.ExtractHeaders(ctx, decoded.Attributes)
		}
		return handler(ctx, decoded)
	}, opts)
}

func stringAttributes(values map[string]types.MessageAttributeValue) map[string]string {
	out := make(map[string]string, len(values))
	for name, value := range values {
		if value.StringValue != nil {
			out[name] = *value.StringValue
		}
	}
	return out
}

func (c *Client) messageAttributes(body []byte, attributes map[string]string) (map[string]types.MessageAttributeValue, int, error) {
	if len(body) == 0 || len(body) > c.cfg.MaxMessageBytes || len(attributes) > 10 {
		return nil, 0, &ConfigError{"Message", "body or attributes exceed supported limits"}
	}
	size := len(body)
	values := make(map[string]types.MessageAttributeValue, len(attributes))
	for key, value := range attributes {
		if key == "" || value == "" {
			return nil, 0, &ConfigError{"Attributes", "names and values are required"}
		}
		if len(key) > c.cfg.MaxMessageBytes-size || len(value) > c.cfg.MaxMessageBytes-size-len(key) ||
			len("String") > c.cfg.MaxMessageBytes-size-len(key)-len(value) {
			return nil, 0, &ConfigError{"Attributes", "message exceeds the size limit"}
		}
		size += len(key) + len(value) + len("String")
		values[key] = types.MessageAttributeValue{DataType: aws.String("String"), StringValue: aws.String(value)}
	}
	return values, size, nil
}
