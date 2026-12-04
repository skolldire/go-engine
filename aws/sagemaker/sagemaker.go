// Package sagemaker invokes named Amazon SageMaker endpoints with typed JSON.
package sagemaker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"regexp"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/sagemakerruntime"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidResponse means the endpoint response cannot be decoded as the requested JSON type.
var ErrInvalidResponse = errors.New("aws/sagemaker: invalid JSON prediction")

// ConfigError describes invalid client settings or request input.
type ConfigError = core.ConfigError

// Config selects the name of a deployed real-time inference endpoint.
type Config struct {
	EndpointName string `mapstructure:"endpoint_name"`
}

// DefaultConfig leaves the endpoint name for the caller to select.
func DefaultConfig() Config { return Config{} }

var endpointName = regexp.MustCompile(`^[a-zA-Z0-9](-*[a-zA-Z0-9])*$`)

// Validate checks the configured endpoint name.
func (cfg Config) Validate() error {
	if len(cfg.EndpointName) > 63 || !endpointName.MatchString(cfg.EndpointName) {
		return &ConfigError{Field: "endpoint_name", Reason: "requires a SageMaker endpoint name of at most 63 characters"}
	}
	return nil
}

// Client invokes the configured endpoint in the session's account and region.
type Client struct {
	session  *core.Session
	native   *sdk.Client
	endpoint string
}

// New configures the client without making a request.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), endpoint: cfg.EndpointName}, nil
}

// Raw returns the native SageMaker Runtime client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

const (
	jsonMediaType   = "application/json"
	maxPayloadBytes = 6 << 20
)

// InvokeOptions bounds the JSON request and response. Zero selects the default.
type InvokeOptions struct {
	MaxRequestBytes, MaxResponseBytes int
}

// InvokeJSON encodes a Go value and decodes the endpoint response into Output.
func InvokeJSON[Input, Output any](ctx context.Context, c *Client, input Input) (Output, error) {
	return InvokeJSONWithOptions[Input, Output](ctx, c, input, InvokeOptions{})
}

// InvokeJSONWithOptions applies application-specific JSON size limits.
func InvokeJSONWithOptions[Input, Output any](ctx context.Context, c *Client, input Input, opts InvokeOptions) (Output, error) {

	var zero Output
	if opts.MaxRequestBytes < 0 || opts.MaxRequestBytes > maxPayloadBytes || opts.MaxResponseBytes < 0 || opts.MaxResponseBytes > maxPayloadBytes {
		return zero, &ConfigError{Field: "limits", Reason: "requires request and response limits from 0 to 6 MiB"}
	}
	if opts.MaxRequestBytes == 0 {
		opts.MaxRequestBytes = maxPayloadBytes
	}
	if opts.MaxResponseBytes == 0 {
		opts.MaxResponseBytes = maxPayloadBytes
	}
	body, err := json.Marshal(input)
	if err != nil || len(body) > opts.MaxRequestBytes || bytes.Equal(body, []byte("null")) {
		return zero, &ConfigError{Field: "input", Reason: "requires non-null JSON within the configured request limit"}
	}
	result, err := core.Call(ctx, c.session, nil, "invoke endpoint", c.endpoint, func(ctx context.Context) (*sdk.InvokeEndpointOutput, error) {
		return c.native.InvokeEndpoint(ctx, &sdk.InvokeEndpointInput{
			EndpointName: aws.String(c.endpoint), Body: body, ContentType: aws.String(jsonMediaType), Accept: aws.String(jsonMediaType),
		})
	})
	if err != nil {
		return zero, err
	}
	if len(result.Body) > opts.MaxResponseBytes {
		return zero, ErrInvalidResponse
	}
	return decode[Output](result.Body, aws.ToString(result.ContentType))
}

func decode[Output any](body []byte, mediaType string) (Output, error) {
	var zero, result Output
	kind, _, err := mime.ParseMediaType(mediaType)
	if err != nil || kind != jsonMediaType || len(body) > maxPayloadBytes || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		return zero, ErrInvalidResponse
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if decoder.Decode(&result) != nil || decoder.Decode(new(any)) != io.EOF {
		return zero, ErrInvalidResponse
	}
	return result, nil
}
