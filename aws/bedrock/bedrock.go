// Package bedrock calls Amazon Bedrock Runtime with typed JSON results.
package bedrock

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidResponse means the model result could not be decoded or validated.
var ErrInvalidResponse = errors.New("aws/bedrock: model returned an invalid structured result")

// ConfigError describes invalid client settings or request input.
type ConfigError = core.ConfigError

// Config selects a Bedrock model or inference profile.
type Config struct {
	ModelID             string `mapstructure:"model_id"`
	MaxTokens           int32  `mapstructure:"max_tokens"`
	EmbeddingDimensions int    `mapstructure:"embedding_dimensions"`
}

// DefaultConfig sets a 256-token output budget and 1024 embedding dimensions.
func DefaultConfig() Config { return Config{MaxTokens: 256, EmbeddingDimensions: 1024} }

// Validate checks the model identifier and output budget.
func (cfg Config) Validate() error {
	if cfg.ModelID == "" || len(cfg.ModelID) > 2048 || !utf8.ValidString(cfg.ModelID) || strings.ContainsFunc(cfg.ModelID, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return &ConfigError{Field: "model_id", Reason: "requires a model or inference profile identifier"}
	}
	if cfg.MaxTokens < 0 {
		return &ConfigError{Field: "max_tokens", Reason: "must be nonnegative"}
	}
	switch cfg.EmbeddingDimensions {
	case 0, 256, 512, 1024:
	default:
		return &ConfigError{Field: "embedding_dimensions", Reason: "must be 256, 512, or 1024 (default)"}
	}
	return nil
}

// Client invokes the configured Bedrock model.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
}

// New configures a Bedrock Runtime client without making a request.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = DefaultConfig().MaxTokens
	}
	if cfg.EmbeddingDimensions == 0 {
		cfg.EmbeddingDimensions = DefaultConfig().EmbeddingDimensions
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg}, nil
}

// Raw returns the native Bedrock Runtime client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Request separates system instructions from user input and declares the JSON
// object schema for the response. Validate checks the decoded Go value.
type Request[T any] struct {
	System   string
	Prompt   string
	Schema   json.RawMessage
	Validate func(T) error
}

const (
	resultTool     = "return_result"
	maxInputBytes  = 64 << 10
	maxSchemaBytes = 16 << 10
)

// ConverseJSON requests one tool call and validates its arguments as a Go value.
// The tool is a response format. It is never executed by the client.
func ConverseJSON[T any](ctx context.Context, c *Client, req Request[T]) (T, error) {
	value, _, err := ConverseJSONWithMetadata(ctx, c, req, GenerationOptions{})
	return value, err
}

// GenerationOptions applies per-request inference settings.
type GenerationOptions struct {
	MaxTokens   *int32
	Temperature *float32
}

// ConverseJSONWithMetadata returns validated tool arguments and model metadata.
func ConverseJSONWithMetadata[T any](ctx context.Context, c *Client, req Request[T], opts GenerationOptions) (T, TextResult, error) {
	return converseJSON(ctx, c, req, opts, false)
}

// ConverseJSONWithSchema explicitly requests Bedrock's native JSON Schema
// output. It does not retry with tool choice or plain text. Use only with
// a model supporting this format. Validate checks the decoded result locally.
func ConverseJSONWithSchema[T any](ctx context.Context, c *Client, req Request[T], opts GenerationOptions) (T, TextResult, error) {
	return converseJSON(ctx, c, req, opts, true)
}

func converseJSON[T any](ctx context.Context, c *Client, req Request[T], opts GenerationOptions, nativeSchema bool) (T, TextResult, error) {
	var zero T
	if strings.TrimSpace(req.Prompt) == "" || len(req.Prompt)+len(req.System) > maxInputBytes || !utf8.ValidString(req.Prompt) || !utf8.ValidString(req.System) {
		return zero, TextResult{}, &ConfigError{Field: "prompt", Reason: "requires UTF-8 input totaling at most 64 KiB"}
	}
	if req.Validate == nil {
		return zero, TextResult{}, &ConfigError{Field: "validate", Reason: "a result validator is required"}
	}
	var schema map[string]any
	if len(req.Schema) > maxSchemaBytes || json.Unmarshal(req.Schema, &schema) != nil || schema["type"] != "object" {
		return zero, TextResult{}, &ConfigError{Field: "schema", Reason: "requires a JSON object schema of at most 16 KiB"}
	}
	maxTokens := opts.MaxTokens
	if maxTokens == nil {
		maxTokens = aws.Int32(c.cfg.MaxTokens)
	}
	input := &sdk.ConverseInput{
		ModelId:         aws.String(c.cfg.ModelID),
		Messages:        []types.Message{{Role: types.ConversationRoleUser, Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: req.Prompt}}}},
		InferenceConfig: &types.InferenceConfiguration{MaxTokens: maxTokens, Temperature: opts.Temperature},
	}
	payload := toolPayload
	if nativeSchema {
		input.OutputConfig = &types.OutputConfig{TextFormat: &types.OutputFormat{
			Type:      types.OutputFormatTypeJsonSchema,
			Structure: &types.OutputFormatStructureMemberJsonSchema{Value: types.JsonSchemaDefinition{Name: aws.String(resultTool), Schema: aws.String(string(req.Schema))}},
		}}
		payload = schemaPayload
	} else {
		input.ToolConfig = &types.ToolConfiguration{
			Tools: []types.Tool{&types.ToolMemberToolSpec{Value: types.ToolSpecification{
				Name: aws.String(resultTool), Description: aws.String("Return the final result using the requested response schema."),
				InputSchema: &types.ToolInputSchemaMemberJson{Value: document.NewLazyDocument(schema)},
			}}},
			ToolChoice: &types.ToolChoiceMemberAny{},
		}
	}
	if req.System != "" {
		input.System = []types.SystemContentBlock{&types.SystemContentBlockMemberText{Value: req.System}}
	}
	out, err := core.Call(ctx, c.session, nil, "converse", c.cfg.ModelID, func(ctx context.Context) (*sdk.ConverseOutput, error) {
		return c.native.Converse(ctx, input)
	})
	if err != nil {
		return zero, TextResult{}, err
	}
	meta := TextResult{Model: c.cfg.ModelID, StopReason: string(out.StopReason), Usage: tokenUsage(out.Usage)}
	body, err := payload(out)
	if err != nil {
		return zero, meta, err
	}
	value, err := decode(body, req.Validate)
	return value, meta, err
}

func schemaPayload(out *sdk.ConverseOutput) ([]byte, error) {
	message, ok := out.Output.(*types.ConverseOutputMemberMessage)
	if !ok || out.StopReason != types.StopReasonEndTurn || message.Value.Role != types.ConversationRoleAssistant || len(message.Value.Content) != 1 {
		return nil, ErrInvalidResponse
	}
	text, ok := message.Value.Content[0].(*types.ContentBlockMemberText)
	if !ok || len(text.Value) > maxInputBytes {
		return nil, ErrInvalidResponse
	}
	return []byte(text.Value), nil
}

func toolPayload(out *sdk.ConverseOutput) ([]byte, error) {
	message, ok := out.Output.(*types.ConverseOutputMemberMessage)
	if !ok || out.StopReason != types.StopReasonToolUse || message.Value.Role != types.ConversationRoleAssistant {
		return nil, ErrInvalidResponse
	}
	var body []byte
	for _, block := range message.Value.Content {
		tool, ok := block.(*types.ContentBlockMemberToolUse)
		if !ok {
			continue
		}
		if body != nil || aws.ToString(tool.Value.Name) != resultTool || tool.Value.Input == nil {
			return nil, ErrInvalidResponse
		}
		var err error
		body, err = tool.Value.Input.MarshalSmithyDocument()
		if err != nil {
			return nil, ErrInvalidResponse
		}
	}
	return body, nil
}

func decode[T any](body []byte, validate func(T) error) (T, error) {
	var zero, value T
	body = bytes.TrimSpace(body)
	if len(body) == 0 || len(body) > maxInputBytes || body[0] != '{' {
		return zero, ErrInvalidResponse
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF || validate(value) != nil {
		return zero, ErrInvalidResponse
	}
	return value, nil
}

// ModelID returns the configured model or inference profile.
func (c *Client) ModelID() string { return c.cfg.ModelID }

// RequestTimeout returns the configured AWS session timeout.
func (c *Client) RequestTimeout() time.Duration { return c.session.Timeout() }

// MaxTokens returns the configured default generation budget.
func (c *Client) MaxTokens() int32 { return c.cfg.MaxTokens }
