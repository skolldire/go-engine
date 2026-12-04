package llm

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// Role identifies the speaker in a conversation.
type Role string

const (
	// RoleSystem supplies instructions before the first turn.
	RoleSystem Role = "system"
	// RoleUser identifies input from the user.
	RoleUser Role = "user"
	// RoleAssistant identifies a previous model response.
	RoleAssistant Role = "assistant"
)

// Message is one text message in a conversation.
type Message struct {
	Role Role
	Text string
}

// ChatRequest contains the conversation history and optional per-call settings.
type ChatRequest struct {
	Messages    []Message
	MaxTokens   int32
	Temperature *float64
}

// Validate checks the shared text-chat contract.
func (r ChatRequest) Validate() error {
	if len(r.Messages) == 0 || len(r.Messages) > 1024 {
		return &ConfigError{"messages", "requires 1 to 1024 messages"}
	}
	if r.MaxTokens < 0 {
		return &ConfigError{"max_tokens", "must be nonnegative"}
	}
	if t := r.Temperature; t != nil && (math.IsNaN(*t) || *t < 0 || *t > 1) {
		return &ConfigError{"temperature", "must be between 0 and 1"}
	}
	remaining := 64 << 10
	var turns int
	for _, msg := range r.Messages {
		if !utf8.ValidString(msg.Text) || strings.TrimSpace(msg.Text) == "" || len(msg.Text) > remaining {
			return &ConfigError{"messages", "requires nonempty UTF-8 text totaling at most 64 KiB"}
		}
		switch msg.Role {
		case RoleSystem:
			if turns != 0 {
				return &ConfigError{"messages", "system instructions must precede all turns"}
			}
		case RoleUser, RoleAssistant:
			if turns == 0 && msg.Role != RoleUser {
				return &ConfigError{"messages", "the first turn must be from the user"}
			}
			turns++
		default:
			return &ConfigError{"messages", "unknown role"}
		}
		remaining -= len(msg.Text)
	}
	if turns == 0 {
		return &ConfigError{"messages", "requires a user turn"}
	}
	return nil
}

// Usage reports provider-reported token counts.
type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

// Summary describes a completed response. Usage is nil if the provider omitted it.
type Summary struct {
	Model        string
	FinishReason string
	Usage        *Usage
}

// ChatResponse contains assistant text and completion metadata.
type ChatResponse struct {
	Text string
	Summary
}

// ChatProvider runs multi-turn conversations alongside the structured Provider port.
// Stream calls yield serially for each nonempty text fragment. Returning an error
// from yield stops the stream and returns that error to the caller.
type ChatProvider interface {
	Chat(context.Context, ChatRequest) (ChatResponse, error)
	Stream(context.Context, ChatRequest, func(string) error) (Summary, error)
}

// ErrThrottled indicates a provider rate or quota limit.
var ErrThrottled = errors.New("llm: request throttled")

// ThrottleError carries an optional provider-supplied retry delay.
type ThrottleError struct {
	RetryAfter time.Duration
	Cause      error
}

func (e *ThrottleError) Error() string { return ErrThrottled.Error() }
func (e *ThrottleError) Unwrap() []error {
	if e.Cause == nil {
		return []error{ErrThrottled}
	}
	return []error{ErrThrottled, e.Cause}
}
