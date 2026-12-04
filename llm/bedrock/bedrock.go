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
type Client struct{ aws *awsbedrock.Client }

var _ llm.Provider = (*Client)(nil)

// New adapts a configured Bedrock client without another AWS session.
func New(client *awsbedrock.Client) (*Client, error) {
	if client == nil {
		return nil, &llm.ConfigError{Field: "bedrock", Reason: "requires a configured AWS Bedrock client"}
	}
	return &Client{aws: client}, nil
}

// Converse returns structured tool arguments from the configured Bedrock model.
func (c *Client) Converse(ctx context.Context, in llm.Input) (json.RawMessage, error) {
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

// ConverseStructured returns tool arguments and completion metadata.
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
	body, meta, err := awsbedrock.ConverseJSONWithMetadata(ctx, c.aws, awsbedrock.Request[json.RawMessage]{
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
