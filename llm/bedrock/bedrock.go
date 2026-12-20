// Package bedrock adapts the AWS Bedrock client to the llm port.
package bedrock

import (
	"context"
	"encoding/json"
	"errors"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/llm"
)

// Client uses an existing Bedrock client and its configured model.
type Client struct {
	aws          *awsbedrock.Client
	nativeSchema bool
}

var _ llm.Provider = (*Client)(nil)

// New adapts a configured Bedrock client without another AWS session.
func New(client *awsbedrock.Client) (*Client, error) {
	if client == nil {
		return nil, &llm.ConfigError{Field: "bedrock", Reason: "requires a configured AWS Bedrock client"}
	}
	return &Client{aws: client}, nil
}

// NewWithJSONSchema selects native structured output for both JSON methods.
// New keeps the existing forced-tool strategy. Neither probes the model.
func NewWithJSONSchema(client *awsbedrock.Client) (*Client, error) {
	c, err := New(client)
	if err != nil {
		return nil, err
	}
	c.nativeSchema = true
	return c, nil
}

// Converse returns structured JSON from the configured model.
func (c *Client) Converse(ctx context.Context, in llm.Input) (json.RawMessage, error) {
	if c.nativeSchema {
		body, _, err := c.ConverseStructured(ctx, in, llm.GenerationOptions{})
		return body, err
	}
	if ctx == nil {
		return nil, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	body, err := awsbedrock.ConverseJSON(ctx, c.aws, awsbedrock.Request[json.RawMessage]{
		System: in.System, Prompt: in.Prompt, Schema: in.Schema,
		Validate: func(json.RawMessage) error { return nil },
	})
	return body, conversationError(err)
}

// ConverseStructured returns structured output and completion metadata.
func (c *Client) ConverseStructured(ctx context.Context, in llm.Input, opts llm.GenerationOptions) (json.RawMessage, llm.Summary, error) {
	if ctx == nil {
		return nil, llm.Summary{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := in.Validate(); err != nil {
		return nil, llm.Summary{}, err
	}
	if err := opts.Validate(); err != nil {
		return nil, llm.Summary{}, err
	}
	if opts.MaxTokens != nil && *opts.MaxTokens == 0 {
		return nil, llm.Summary{}, llm.ErrUnsupported
	}
	settings := awsbedrock.GenerationOptions{MaxTokens: opts.MaxTokens}
	if opts.Temperature != nil {
		temp := float32(*opts.Temperature)
		settings.Temperature = &temp
	}
	invoke := awsbedrock.ConverseJSONWithMetadata[json.RawMessage]
	if c.nativeSchema {
		invoke = awsbedrock.ConverseJSONWithSchema[json.RawMessage]
	}
	body, meta, err := invoke(ctx, c.aws, awsbedrock.Request[json.RawMessage]{
		System: in.System, Prompt: in.Prompt, Schema: in.Schema, Validate: func(json.RawMessage) error { return nil },
	}, settings)
	details := summary(meta)
	if err != nil {
		switch details.FinishReason {
		case "length":
			err = errors.Join(llm.ErrTruncated, err)
		case "content_filter":
			err = errors.Join(llm.ErrFiltered, err)
		}
	}
	return body, details, conversationError(err)
}
