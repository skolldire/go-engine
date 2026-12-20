package bedrock

import (
	"context"
	"errors"
	"strings"
	"time"

	smithyhttp "github.com/aws/smithy-go/transport/http"
	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/retryafter"
)

var _ llm.ChatProvider = (*Client)(nil)

// Chat returns text and usage for the supplied conversation.
func (c *Client) Chat(ctx context.Context, in llm.ChatRequest) (llm.ChatResponse, error) {
	if ctx == nil {
		return llm.ChatResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := in.Validate(); err != nil {
		return llm.ChatResponse{}, err
	}
	if err := c.checkChat(Chat, in); err != nil {
		return llm.ChatResponse{}, err
	}
	result, err := c.aws.ConverseText(ctx, nativeText(in))
	return llm.ChatResponse{Text: result.Text, Summary: summary(result)}, conversationError(err)
}

// Stream emits Bedrock ConverseStream text deltas and returns usage at the end.
func (c *Client) Stream(ctx context.Context, in llm.ChatRequest, yield func(string) error) (llm.Summary, error) {
	if ctx == nil || yield == nil {
		return llm.Summary{}, &llm.ConfigError{Field: "stream", Reason: "requires a context and a text callback"}
	}
	if err := in.Validate(); err != nil {
		return llm.Summary{}, err
	}
	if err := c.checkChat(Stream, in); err != nil {
		return llm.Summary{}, err
	}
	var consumerErr error
	result, err := c.aws.StreamText(ctx, nativeText(in), func(text string) error {
		consumerErr = yield(text)
		return consumerErr
	})
	if consumerErr != nil {
		return summary(result), consumerErr
	}
	return summary(result), conversationError(err)
}

func nativeText(in llm.ChatRequest) awsbedrock.TextRequest {
	out := awsbedrock.TextRequest{MaxTokens: in.MaxTokens}
	if in.Temperature != nil {
		temperature := float32(*in.Temperature)
		out.Temperature = &temperature
	}
	for _, msg := range in.Messages {
		if msg.Role == llm.RoleSystem {
			out.System = append(out.System, msg.Text)
		} else {
			out.Messages = append(out.Messages, awsbedrock.TextMessage{Role: string(msg.Role), Text: msg.Text})
		}
	}
	return out
}

func summary(result awsbedrock.TextResult) llm.Summary {
	finish := result.StopReason
	switch finish {
	case "end_turn", "stop_sequence":
		finish = "stop"
	case "max_tokens", "model_context_window_exceeded":
		finish = "length"
	case "guardrail_intervened", "content_filtered":
		finish = "content_filter"
	}
	out := llm.Summary{Model: result.Model, FinishReason: finish}
	if result.Usage != nil {
		out.Usage = &llm.Usage{InputTokens: int(result.Usage.Input), OutputTokens: int(result.Usage.Output), TotalTokens: int(result.Usage.Total)}
	}
	return out
}

func conversationError(err error) error {
	var api interface {
		ErrorCode() string
		ErrorMessage() string
	}
	if errors.As(err, &api) && api.ErrorCode() == "ValidationException" {
		detail := strings.ToLower(api.ErrorMessage())
		if strings.Contains(detail, "not supported") || strings.Contains(detail, "does not support") {
			return &llm.Failure{Class: llm.ErrUnsupported, Cause: err}
		}
	}
	switch {
	case errors.Is(err, awsbedrock.ErrInvalidResponse):
		return errors.Join(llm.ErrInvalidResponse, err)
	case errors.Is(err, core.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return errors.Join(llm.ErrTimeout, err)
	case errors.Is(err, core.ErrThrottled):
		var response *smithyhttp.ResponseError
		if errors.As(err, &response) && response.Response != nil && response.Response.Response != nil {
			return retryafter.Throttle(response.Response.Header, false, time.Now(), err)
		}
		return &llm.ThrottleError{Cause: err}
	default:
		return err
	}
}
