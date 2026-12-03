// Package firehose publishes newline-delimited JSON to Amazon Data Firehose.
package firehose

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ConfigError describes invalid client settings or request input.
type ConfigError = core.ConfigError

// Config selects the name of a delivery stream.
type Config struct {
	StreamName string `mapstructure:"stream_name"`
}

// DefaultConfig leaves the stream name for the caller to select.
func DefaultConfig() Config { return Config{} }

var streamName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// Validate checks the configured stream name.
func (cfg Config) Validate() error {
	if len(cfg.StreamName) > 64 || !streamName.MatchString(cfg.StreamName) {
		return &ConfigError{Field: "stream_name", Reason: "requires a Firehose stream name of at most 64 characters"}
	}
	return nil
}

// Client publishes to the configured stream in the session's account and region.
type Client struct {
	session *core.Session
	native  *sdk.Client
	stream  string
}

// New configures the client without making a request.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), stream: cfg.StreamName}, nil
}

// Raw returns the native Firehose client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

const maxRecordBytes = 1000 << 10

// PutJSON sends one JSON line and returns the Firehose record ID once accepted.
func PutJSON[T any](ctx context.Context, c *Client, value T) (string, error) {
	body, err := encode(value)
	if err != nil {
		return "", err
	}
	result, err := core.Call(ctx, c.session, nil, "put record", c.stream, func(ctx context.Context) (*sdk.PutRecordOutput, error) {
		return c.native.PutRecord(ctx, &sdk.PutRecordInput{
			DeliveryStreamName: aws.String(c.stream), Record: &types.Record{Data: body},
		})
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(result.RecordId), nil
}

func encode(value any) ([]byte, error) {
	body, err := json.Marshal(value)
	if err != nil || len(body) >= maxRecordBytes || bytes.Equal(body, []byte("null")) {
		return nil, &ConfigError{Field: "record", Reason: "requires non-null JSON within 1000 KiB including its newline"}
	}
	return append(body, '\n'), nil
}
