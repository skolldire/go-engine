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
	if errors.Is(err, awsbedrock.ErrInvalidResponse) {
		return nil, errors.Join(llm.ErrInvalidResponse, err)
	}
	return body, err
}
