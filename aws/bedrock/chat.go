package bedrock

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

// TextMessage is a user or assistant turn.
type TextMessage struct {
	Role string
	Text string
}

// TextRequest specifies system instructions, history and inference settings.
type TextRequest struct {
	System      []string
	Messages    []TextMessage
	MaxTokens   int32
	Temperature *float32
}

// TokenUsage reports the input, output and total tokens.
type TokenUsage struct {
	Input, Output, Total int32
}

// TextResult contains the text and metadata reported by Bedrock.
type TextResult struct {
	Text       string
	Model      string
	StopReason string
	Usage      *TokenUsage
}

func (c *Client) textInput(in TextRequest) (sdk.ConverseInput, error) {
	if in.MaxTokens < 0 || len(in.Messages) == 0 {
		return sdk.ConverseInput{}, &ConfigError{Field: "messages", Reason: "requires messages and a nonnegative token limit"}
	}
	if v := in.Temperature; v != nil && !(*v >= 0 && *v <= 1) {
		return sdk.ConverseInput{}, &ConfigError{Field: "temperature", Reason: "must be between 0 and 1"}
	}
	maxTokens := in.MaxTokens
	if maxTokens == 0 {
		maxTokens = c.cfg.MaxTokens
	}
	out := sdk.ConverseInput{
		ModelId:         aws.String(c.cfg.ModelID),
		InferenceConfig: &types.InferenceConfiguration{MaxTokens: aws.Int32(maxTokens), Temperature: in.Temperature},
	}
	for _, system := range in.System {
		out.System = append(out.System, &types.SystemContentBlockMemberText{Value: system})
	}
	for _, message := range in.Messages {
		role := types.ConversationRole(message.Role)
		if role != types.ConversationRoleUser && role != types.ConversationRoleAssistant {
			return sdk.ConverseInput{}, &ConfigError{Field: "messages", Reason: "requires user or assistant roles"}
		}
		out.Messages = append(out.Messages, types.Message{Role: role,
			Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: message.Text}}})
	}
	return out, nil
}

// ConverseText sends text turns and returns model text and usage.
func (c *Client) ConverseText(ctx context.Context, in TextRequest) (TextResult, error) {
	input, err := c.textInput(in)
	if err != nil {
		return TextResult{}, err
	}
	return core.Call(ctx, c.session, nil, "converse text", c.cfg.ModelID, func(ctx context.Context) (TextResult, error) {
		out, err := c.native.Converse(ctx, &input)
		if err != nil {
			return TextResult{}, err
		}
		message, ok := out.Output.(*types.ConverseOutputMemberMessage)
		if !ok || message.Value.Role != types.ConversationRoleAssistant || out.StopReason == "" {
			return TextResult{}, ErrInvalidResponse
		}
		var text strings.Builder
		for _, block := range message.Value.Content {
			if part, ok := block.(*types.ContentBlockMemberText); ok {
				text.WriteString(part.Value)
			}
		}
		return TextResult{Text: text.String(), Model: c.cfg.ModelID, StopReason: string(out.StopReason), Usage: tokenUsage(out.Usage)}, nil
	})
}

// StreamText streams text fragments and returns metadata after the stream closes.
func (c *Client) StreamText(ctx context.Context, in TextRequest, yield func(string) error) (TextResult, error) {
	if yield == nil {
		return TextResult{}, &ConfigError{Field: "yield", Reason: "requires a text callback"}
	}
	input, err := c.textInput(in)
	if err != nil {
		return TextResult{}, err
	}
	return c.streamOnceVisible(ctx, yield, func(ctx context.Context, emit func(string) error) (TextResult, error) {
		out, err := c.native.ConverseStream(ctx, &sdk.ConverseStreamInput{
			ModelId: input.ModelId, System: input.System, Messages: input.Messages, InferenceConfig: input.InferenceConfig,
		})
		if err != nil {
			return TextResult{}, err
		}
		stream := out.GetStream()
		if stream == nil {
			return TextResult{}, ErrInvalidResponse
		}
		defer func() { _ = stream.Close() }()
		return collectText(ctx, stream.Events(), stream.Err, c.cfg.ModelID, emit)
	})
}

func collectText(ctx context.Context, events <-chan types.ConverseStreamOutput, streamErr func() error, model string, yield func(string) error) (TextResult, error) {
	result := TextResult{Model: model}
	for {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case event, open := <-events:
			if !open {
				if err := streamErr(); err != nil {
					return result, err
				}
				if err := ctx.Err(); err != nil {
					return result, err
				}
				if result.StopReason == "" {
					return result, errors.Join(ErrInvalidResponse, io.ErrUnexpectedEOF)
				}
				return result, nil
			}
			switch event := event.(type) {
			case *types.ConverseStreamOutputMemberContentBlockDelta:
				delta, ok := event.Value.Delta.(*types.ContentBlockDeltaMemberText)
				if ok && delta.Value != "" {
					if err := yield(delta.Value); err != nil {
						return result, err
					}
				}
			case *types.ConverseStreamOutputMemberMessageStop:
				result.StopReason = string(event.Value.StopReason)
			case *types.ConverseStreamOutputMemberMetadata:
				result.Usage = tokenUsage(event.Value.Usage)
			}
		}
	}
}

func tokenUsage(native *types.TokenUsage) *TokenUsage {
	if native == nil {
		return nil
	}
	return &TokenUsage{Input: aws.ToInt32(native.InputTokens), Output: aws.ToInt32(native.OutputTokens), Total: aws.ToInt32(native.TotalTokens)}
}

// Session middleware may re-enter the operation serially. Once a callback has
// observed a fragment, return the original outcome without replaying the stream.
func (c *Client) streamOnceVisible(ctx context.Context, yield func(string) error, send func(context.Context, func(string) error) (TextResult, error)) (TextResult, error) {
	var visible bool
	var result TextResult
	var failure error
	return core.Call(ctx, c.session, nil, "converse stream", c.cfg.ModelID, func(ctx context.Context) (TextResult, error) {
		if !visible {
			result, failure = send(ctx, func(part string) error { visible = true; return yield(part) })
		}
		return result, failure
	})
}
