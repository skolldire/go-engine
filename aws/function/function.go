// Package function invokes named Lambda functions through a JSON port.
package function

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/skolldire/go-engine/aws/core"
)

const maxPayloadBytes = 6 << 20

// ErrFunction indicates a failure reported by the invoked function.
var ErrFunction = errors.New("function reported failure")

// Config bounds synchronous request and response sizes.
type Config struct {
	MaxPayloadBytes int `json:"max_payload_bytes" mapstructure:"max_payload_bytes"`
}

// ConfigError describes rejected settings.
type ConfigError = core.ConfigError

// DefaultConfig returns a 6 MiB payload limit.
func DefaultConfig() Config { return Config{MaxPayloadBytes: maxPayloadBytes} }

// Validate checks the size limit. Zero selects the default.
func (c Config) Validate() error {
	if c.MaxPayloadBytes < 0 || c.MaxPayloadBytes > maxPayloadBytes {
		return &ConfigError{Field: "MaxPayloadBytes", Reason: "must be between 0 and 6 MiB"}
	}
	return nil
}

// Invoker invokes a named function with a JSON byte payload.
type Invoker interface {
	Invoke(context.Context, string, []byte) ([]byte, error)
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client implements Invoker using Lambda.
type Client struct {
	session *core.Session
	native  *lambda.Client
	wrap    core.Middleware
	limit   int
}

// New constructs an invoker without an AWS request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxPayloadBytes == 0 {
		cfg.MaxPayloadBytes = DefaultConfig().MaxPayloadBytes
	}
	return &Client{session, lambda.NewFromConfig(session.Raw()), deps.Wrap, cfg.MaxPayloadBytes}, nil
}

// Raw returns the SDK client for advanced operations.
func (c *Client) Raw() *lambda.Client { return c.native }

// Invoke runs a named function synchronously.
func (c *Client) Invoke(ctx context.Context, name string, body []byte) ([]byte, error) {
	if name == "" || len(name) > 64 || strings.ContainsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '-'
	}) {
		return nil, &ConfigError{Field: "Name", Reason: "must be a function name"}
	}
	if len(body) > c.limit || !json.Valid(body) {
		return nil, &ConfigError{Field: "Payload", Reason: "must be valid JSON within the size limit"}
	}
	return core.Call(ctx, c.session, c.wrap, "invoke function", name, func(ctx context.Context) ([]byte, error) {
		out, err := c.native.Invoke(ctx, &lambda.InvokeInput{FunctionName: aws.String(name), Payload: body})
		if err != nil {
			return nil, err
		}
		if aws.ToString(out.FunctionError) != "" {
			return nil, ErrFunction
		}
		if len(out.Payload) > c.limit {
			return nil, &ConfigError{Field: "Response", Reason: "exceeds the size limit"}
		}
		return out.Payload, nil
	})
}

// Invoke converts typed request and response values to and from JSON.
func Invoke[Req, Resp any](ctx context.Context, invoker Invoker, name string, request Req) (Resp, error) {
	var response Resp
	body, err := json.Marshal(request)
	if err != nil {
		return response, errors.Join(core.ErrInvalidInput, err)
	}
	out, err := invoker.Invoke(ctx, name, body)
	if err != nil {
		return response, err
	}
	if err = json.Unmarshal(out, &response); err != nil {
		return response, errors.Join(core.ErrInvalidInput, err)
	}
	return response, nil
}
