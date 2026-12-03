// Package pubsub publishes JSON notifications by topic name and sends SMS.
package pubsub

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/skolldire/go-engine/aws/core"
)

const messageLimit = 256 << 10

// Config sets a payload limit and bounds the topic cache.
type Config struct {
	MaxMessageBytes int `json:"max_message_bytes" mapstructure:"max_message_bytes"`
	MaxCachedTopics int `json:"max_cached_topics" mapstructure:"max_cached_topics"`
}

// ConfigError describes rejected input.
type ConfigError = core.ConfigError

// DefaultConfig caps messages at 256 KiB and the cache at 128 names.
func DefaultConfig() Config { return Config{MaxMessageBytes: messageLimit, MaxCachedTopics: 128} }

// Validate checks the payload and topic cache settings. Zero selects the default.
func (c Config) Validate() error {
	if c.MaxMessageBytes < 0 || c.MaxMessageBytes > messageLimit {
		return &ConfigError{Field: "MaxMessageBytes", Reason: "must be between 0 and 262144"}
	}
	if c.MaxCachedTopics < 0 {
		return &ConfigError{Field: "MaxCachedTopics", Reason: "must be nonnegative"}
	}
	return nil
}

// Publisher is the application notification port.
type Publisher interface {
	Publish(context.Context, string, any, map[string]string) (string, error)
	SMS(context.Context, string, string) (string, error)
}

// Dependencies contains optional operation middleware.
type Dependencies struct {
	Wrap          core.Middleware
	InjectHeaders func(context.Context, map[string]string) map[string]string
}

// Client publishes notifications through SNS.
type Client struct {
	session       *core.Session
	native        *sns.Client
	wrap          core.Middleware
	injectHeaders func(context.Context, map[string]string) map[string]string
	cfg           Config
	mu            sync.Mutex
	topics        map[string]string
}

// New constructs an SNS publisher without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxMessageBytes == 0 {
		cfg.MaxMessageBytes = DefaultConfig().MaxMessageBytes
	}
	if cfg.MaxCachedTopics == 0 {
		cfg.MaxCachedTopics = DefaultConfig().MaxCachedTopics
	}
	return &Client{session: session, native: sns.NewFromConfig(session.Raw()), wrap: deps.Wrap, injectHeaders: deps.InjectHeaders, cfg: cfg, topics: make(map[string]string)}, nil
}

// Raw returns the native client.
func (c *Client) Raw() *sns.Client { return c.native }

func validTopic(name string) bool {
	return name != "" && len(name) <= 256 && !strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '-'
	})
}

func (c *Client) resolve(ctx context.Context, name string) (string, error) {
	c.mu.Lock()
	arn := c.topics[name]
	c.mu.Unlock()
	if arn != "" {
		return arn, nil
	}
	var token *string
	for {
		page, err := core.CallRead(ctx, c.session, c.wrap, "list topics", name, func(ctx context.Context) (*sns.ListTopicsOutput, error) {
			return c.native.ListTopics(ctx, &sns.ListTopicsInput{NextToken: token})
		})
		if err != nil {
			return "", err
		}
		for _, topic := range page.Topics {
			arn := aws.ToString(topic.TopicArn)
			if strings.HasSuffix(arn, ":"+name) {
				c.mu.Lock()
				if len(c.topics) >= c.cfg.MaxCachedTopics {
					clear(c.topics)
				}
				c.topics[name] = arn
				c.mu.Unlock()
				return arn, nil
			}
		}
		if page.NextToken == nil || aws.ToString(page.NextToken) == aws.ToString(token) {
			return "", core.OperationError("find topic", name, c.session.Region(), core.ErrNotFound)
		}
		token = page.NextToken
	}
}

// Publish sends a JSON value with optional string attributes to a named standard topic.
func (c *Client) Publish(ctx context.Context, name string, value any, attrs map[string]string) (string, error) {
	if !validTopic(name) {
		return "", &ConfigError{Field: "Topic", Reason: "must be a standard SNS topic name"}
	}
	body, err := json.Marshal(value)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	if c.injectHeaders != nil && ctx != nil {
		attrs = c.injectHeaders(ctx, attrs)
	}
	size := len(body)
	if size > c.cfg.MaxMessageBytes || len(attrs) > 10 {
		return "", &ConfigError{Field: "Payload", Reason: "exceeds message limits"}
	}
	native := make(map[string]types.MessageAttributeValue, len(attrs))
	for key, value := range attrs {
		if key == "" || value == "" || len(key) > c.cfg.MaxMessageBytes-size || len(value) > c.cfg.MaxMessageBytes-size-len(key) ||
			len("String") > c.cfg.MaxMessageBytes-size-len(key)-len(value) {
			return "", &ConfigError{Field: "Attributes", Reason: "invalid or too large"}
		}
		size += len(key) + len(value) + len("String")
		native[key] = types.MessageAttributeValue{DataType: aws.String("String"), StringValue: aws.String(value)}
	}
	arn, err := c.resolve(ctx, name)
	if err != nil {
		return "", err
	}
	id, err := c.publish(ctx, name, &sns.PublishInput{TopicArn: aws.String(arn), Message: aws.String(string(body)), MessageAttributes: native})
	if errors.Is(err, core.ErrNotFound) {
		c.mu.Lock()
		if c.topics[name] == arn {
			delete(c.topics, name)
		}
		c.mu.Unlock()
	}
	return id, err
}

// SMS sends a text message to an E.164 number.
func (c *Client) SMS(ctx context.Context, phone, text string) (string, error) {
	if len(phone) < 3 || len(phone) > 16 || phone[0] != '+' || phone[1] == '0' || text == "" || len(text) > 1600 {
		return "", &ConfigError{Field: "SMS", Reason: "requires E.164 number and at most 1600 bytes"}
	}
	if _, err := strconv.ParseUint(phone[1:], 10, 64); err != nil {
		return "", &ConfigError{Field: "Phone", Reason: "requires an E.164 number"}
	}
	return c.publish(ctx, "SMS", &sns.PublishInput{PhoneNumber: aws.String(phone), Message: aws.String(text)})
}

func (c *Client) publish(ctx context.Context, resource string, in *sns.PublishInput) (string, error) {
	return core.Call(ctx, c.session, c.wrap, "publish", resource, func(ctx context.Context) (string, error) {
		out, err := c.native.Publish(ctx, in)
		if err != nil {
			return "", err
		}
		return aws.ToString(out.MessageId), nil
	})
}
