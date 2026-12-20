package llm

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"
)

// RoleTool identifies an application-supplied result for a previous tool call.
const RoleTool Role = "tool"

// Part is one text, image or document input. Media may be inline or referenced.
type Part struct {
	Text string
	MIME string
	Data []byte
	URI  string
	Name string
}

// ToolCall is an application action requested by the model.
type ToolCall struct {
	ID, Name  string
	Arguments json.RawMessage
}

// Tool declares a model-visible schema and validates arguments locally.
type Tool struct {
	Name, Description string
	Schema            json.RawMessage
	Validate          func(json.RawMessage) error
}

// Turn carries typed conversation content and correlated tool results.
type Turn struct {
	Role       Role
	Parts      []Part
	Calls      []ToolCall
	ToolCallID string
}

// TurnRequest represents a multimodal and tool-enabled conversation.
type TurnRequest struct {
	Turns   []Turn
	Tools   []Tool
	Options GenerationOptions
}

// TurnResult contains generated text and validated application tool requests.
type TurnResult struct {
	Text  string
	Calls []ToolCall
	Summary
}

// Fragment carries a text or tool-argument delta. Completed tool calls appear in TurnResult.
type Fragment struct {
	Text                        string
	ToolIndex                   *int
	ToolID, ToolName, Arguments string
}

// TurnProvider provides multimodal chat with optional application tools.
type TurnProvider interface {
	CompleteTurn(context.Context, TurnRequest) (TurnResult, error)
	StreamTurn(context.Context, TurnRequest, func(Fragment) error) (TurnResult, error)
}

var toolNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func toolObject(raw json.RawMessage) bool {
	var object map[string]json.RawMessage
	return len(raw) > 0 && len(raw) <= 64<<10 && json.Unmarshal(raw, &object) == nil && object != nil
}

// ValidateToolCalls checks IDs, tool names, object arguments and local validators.
func (r TurnRequest) ValidateToolCalls(calls []ToolCall) error {
	if len(calls) > 64 {
		return ErrInvalidResponse
	}
	tools := make(map[string]Tool, len(r.Tools))
	for _, t := range r.Tools {
		tools[t.Name] = t
	}
	seen := make(map[string]bool, len(calls))
	for _, call := range calls {
		tool, known := tools[call.Name]
		if !toolNamePattern.MatchString(call.ID) || seen[call.ID] || !known || !toolObject(call.Arguments) {
			return ErrInvalidResponse
		}
		schema, err := compileSchema(tool.Schema)
		if err != nil || enforceSchema(schema, call.Arguments) != nil || tool.Validate != nil && tool.Validate(call.Arguments) != nil {
			return ErrInvalidResponse
		}

		seen[call.ID] = true
	}
	return nil
}

// Validate checks conversation order, media bounds and tool correlations.
func (r TurnRequest) Validate() error {
	if err := r.Options.Validate(); err != nil {
		return err
	}
	if len(r.Turns) == 0 || len(r.Turns) > 1024 || len(r.Tools) > 64 {
		return &ConfigError{"turns", "requires 1 to 1024 turns and at most 64 tools"}
	}
	tools := make(map[string]bool, len(r.Tools))
	for _, tool := range r.Tools {
		var schema map[string]any
		if !toolNamePattern.MatchString(tool.Name) || tools[tool.Name] ||
			len(tool.Description) > 2048 || len(tool.Schema) > 16<<10 || json.Unmarshal(tool.Schema, &schema) != nil || schema["type"] != "object" {
			return &ConfigError{"tool", "requires a unique name and object schema"}
		}
		if _, err := compileSchema(tool.Schema); err != nil {
			return err
		}
		tools[tool.Name] = true
	}
	remainingText, remainingMedia := 64<<10, 20<<20
	pending := make(map[string]bool)
	seen := make(map[string]bool)
	started := false
	for _, turn := range r.Turns {
		bad := &ConfigError{"turn", "invalid role, content or tool sequence"}
		if len(turn.Parts) > 64 || len(turn.Calls) > 64 || len(turn.Parts) == 0 && len(turn.Calls) == 0 {
			return bad
		}
		if turn.Role != RoleTool && (turn.ToolCallID != "" || len(pending) > 0) {
			return bad
		}
		switch turn.Role {
		case RoleSystem:
			if started || len(turn.Calls) > 0 {
				return bad
			}
		case RoleUser:
			if len(turn.Calls) > 0 {
				return bad
			}
			started = true
		case RoleAssistant:
			if !started {
				return bad
			}
			for _, call := range turn.Calls {
				if !toolNamePattern.MatchString(call.ID) || seen[call.ID] || !tools[call.Name] || !toolObject(call.Arguments) {
					return bad
				}
				pending[call.ID], seen[call.ID] = true, true
				remainingText -= len(call.Arguments)
			}
		case RoleTool:
			if !pending[turn.ToolCallID] || len(turn.Calls) > 0 {
				return bad
			}
			delete(pending, turn.ToolCallID)
		default:
			return bad
		}
		for _, part := range turn.Parts {
			if part.MIME == "" {
				if strings.TrimSpace(part.Text) == "" || !utf8.ValidString(part.Text) || len(part.Data) > 0 || part.URI != "" || part.Name != "" {
					return bad
				}
				remainingText -= len(part.Text)
			} else {
				if turn.Role != RoleUser || part.Text != "" || (len(part.Data) > 0) == (part.URI != "") || len(part.Data) > 10<<20 || len(part.URI) > 2048 || len(part.Name) > 128 {
					return bad
				}
				remainingMedia -= len(part.Data)
			}
			if remainingText < 0 || remainingMedia < 0 {
				return bad
			}
		}
	}
	if !started || len(pending) > 0 {
		return &ConfigError{"turns", "requires a user turn and all pending tool results"}
	}
	return nil
}

// DecodeToolArguments checks a completed call against one tool definition
// and strictly decodes its arguments. It neither approves nor executes a call.
// Validate the complete turn first to detect duplicate call IDs.
func DecodeToolArguments[T any](tool Tool, call ToolCall) (T, error) {
	var zero T
	if !toolNamePattern.MatchString(tool.Name) || len(tool.Schema) > 16<<10 || !toolObject(tool.Schema) {
		return zero, &ConfigError{"tool", "requires a valid name and bounded object schema"}
	}
	req := TurnRequest{Tools: []Tool{tool}}
	if err := req.ValidateToolCalls([]ToolCall{call}); err != nil {
		return zero, err
	}
	return decodeResult(call.Arguments, func(T) error { return nil })
}
