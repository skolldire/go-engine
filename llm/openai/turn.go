package openai

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strings"

	"github.com/skolldire/go-engine/llm"
)

type turnPayload struct {
	Model       string         `json:"model"`
	Messages    []turnMessage  `json:"messages"`
	Tools       []turnTool     `json:"tools,omitempty"`
	MaxTokens   *int32         `json:"max_completion_tokens,omitempty"`
	Temperature *float64       `json:"temperature,omitempty"`
	Stream      bool           `json:"stream,omitempty"`
	Options     *streamOptions `json:"stream_options,omitempty"`
}

type turnMessage struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	Calls      []wireCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type turnTool struct {
	Kind     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description,omitempty"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

type wireCall struct {
	Index    *int   `json:"index,omitempty"`
	ID       string `json:"id,omitempty"`
	Kind     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function"`
}

func (c *Client) turnPayload(in llm.TurnRequest) (turnPayload, error) {
	payload := turnPayload{Model: c.cfg.Model, MaxTokens: in.Options.MaxTokens, Temperature: in.Options.Temperature}
	if err := c.validateChat(); err != nil {
		return payload, err
	}
	if err := in.Validate(); err != nil {
		return payload, err
	}
	for _, definition := range in.Tools {
		tool := turnTool{Kind: "function"}
		tool.Function.Name, tool.Function.Description, tool.Function.Parameters = definition.Name, definition.Description, definition.Schema
		payload.Tools = append(payload.Tools, tool)
	}
	for _, turn := range in.Turns {
		message := turnMessage{Role: string(turn.Role), ToolCallID: turn.ToolCallID}
		for _, call := range turn.Calls {
			item := wireCall{ID: call.ID, Kind: "function"}
			item.Function.Name, item.Function.Arguments = call.Name, string(call.Arguments)
			message.Calls = append(message.Calls, item)
		}
		var text strings.Builder
		var parts []map[string]any
		for _, p := range turn.Parts {
			if p.MIME == "" {
				text.WriteString(p.Text)
				parts = append(parts, map[string]any{"type": "text", "text": p.Text})
				continue
			}
			media, err := mediaPart(p)
			if err != nil {
				return payload, err
			}
			parts = append(parts, media)
		}
		if turn.Role == llm.RoleUser && len(parts) > 0 {
			message.Content = parts
		} else if text.Len() > 0 {
			message.Content = text.String()
		}
		payload.Messages = append(payload.Messages, message)
	}
	return payload, nil
}

func mediaPart(p llm.Part) (map[string]any, error) {
	uri := p.URI
	if uri != "" {
		parsed, err := url.Parse(uri)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
			return nil, &llm.ConfigError{Field: "media", Reason: "requires an HTTPS image reference"}
		}
	} else {
		uri = "data:" + p.MIME + ";base64," + base64.StdEncoding.EncodeToString(p.Data)
	}
	switch p.MIME {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return map[string]any{"type": "image_url", "image_url": map[string]string{"url": uri}}, nil
	case "application/pdf":
		if p.URI == "" && p.Name != "" {
			return map[string]any{"type": "file", "file": map[string]string{"filename": p.Name, "file_data": uri}}, nil
		}
	}
	return nil, llm.ErrUnsupported
}

type turnWire struct {
	chatOutput
	Choices []struct {
		Finish         string `json:"finish_reason"`
		Message, Delta struct {
			Text    string     `json:"content"`
			Refusal string     `json:"refusal"`
			Calls   []wireCall `json:"tool_calls"`
		}
	} `json:"choices"`
}

func (w turnWire) updateResult(out *llm.TurnResult) {
	w.update(&out.Summary)
	if len(w.Choices) == 1 && w.Choices[0].Finish != "" {
		out.FinishReason = w.Choices[0].Finish
	}
}

// CompleteTurn requests text and validated tool calls from Chat Completions.
func (c *Client) CompleteTurn(ctx context.Context, in llm.TurnRequest) (llm.TurnResult, error) {
	if ctx == nil {
		return llm.TurnResult{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	payload, err := c.turnPayload(in)
	if err != nil {
		return llm.TurnResult{}, err
	}
	ctx, stop := context.WithTimeout(ctx, c.cfg.Timeout)
	defer stop()
	res, err := c.post(ctx, c.cfg.Endpoint, payload)
	if err != nil {
		return llm.TurnResult{}, err
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, responseLimit+1))
	if err != nil {
		return llm.TurnResult{}, err
	}
	var wire turnWire
	if len(body) > responseLimit || json.Unmarshal(body, &wire) != nil || len(wire.Choices) != 1 {
		return llm.TurnResult{}, llm.ErrInvalidResponse
	}
	choice := wire.Choices[0]
	out := llm.TurnResult{Text: choice.Message.Text, Summary: llm.Summary{Model: c.cfg.Model}}
	wire.updateResult(&out)
	if choice.Message.Refusal != "" {
		return out, llm.ErrRefused
	}
	for _, call := range choice.Message.Calls {
		if call.Kind != "function" {
			return out, llm.ErrInvalidResponse
		}
		out.Calls = append(out.Calls, llm.ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: json.RawMessage(call.Function.Arguments)})
	}
	return finishTurn(in, out)
}

func finishTurn(in llm.TurnRequest, out llm.TurnResult) (llm.TurnResult, error) {
	switch out.FinishReason {
	case "length":
		out.Calls = nil
		return out, llm.ErrTruncated
	case "content_filter":
		out.Calls = nil
		return out, llm.ErrFiltered
	case "stop":
		if len(out.Calls) == 0 {
			return out, nil
		}
	case "tool_calls":
		if len(out.Calls) > 0 && in.ValidateToolCalls(out.Calls) == nil {
			return out, nil
		}
	}
	out.Calls = nil
	return out, llm.ErrInvalidResponse
}

// StreamTurn yields text and tool argument fragments and validates calls at completion.
func (c *Client) StreamTurn(ctx context.Context, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	if ctx == nil || yield == nil {
		return llm.TurnResult{}, &llm.ConfigError{Field: "stream", Reason: "requires a context and callback"}
	}
	payload, err := c.turnPayload(in)
	if err != nil {
		return llm.TurnResult{}, err
	}
	payload.Stream, payload.Options = true, &streamOptions{IncludeUsage: true}
	ctx, stop := context.WithTimeout(ctx, c.cfg.Timeout)
	defer stop()
	res, err := c.post(ctx, c.cfg.Endpoint, payload)
	if err != nil {
		return llm.TurnResult{}, err
	}
	defer func() { _ = res.Body.Close() }()
	return readTurnStream(ctx, res.Body, c.cfg.Model, in, yield)
}

func readTurnStream(ctx context.Context, body io.Reader, model string, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	out := llm.TurnResult{Summary: llm.Summary{Model: model}}
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), responseLimit)
	var data, text strings.Builder
	var calls []llm.ToolCall
	remaining := responseLimit
	for scanner.Scan() {
		line := scanner.Text()
		if field, ok := strings.CutPrefix(line, "data:"); ok {
			remaining -= len(field) + 1
			if remaining < 0 {
				return out, llm.ErrInvalidResponse
			}
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimPrefix(field, " "))
		}
		if line != "" || data.Len() == 0 {
			continue
		}
		event := data.String()
		data.Reset()
		if event == "[DONE]" {
			out.Text = text.String()
			out.Calls = calls
			return finishTurn(in, out)
		}
		var chunk turnWire
		if json.Unmarshal([]byte(event), &chunk) != nil || len(chunk.Choices) > 1 {
			return out, llm.ErrInvalidResponse
		}
		chunk.updateResult(&out)
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		if delta.Refusal != "" {
			return out, llm.ErrRefused
		}
		if delta.Text != "" {
			text.WriteString(delta.Text)
			if err := yield(llm.Fragment{Text: delta.Text}); err != nil {
				return out, err
			}
		}
		for _, fragment := range delta.Calls {
			if fragment.Index == nil || *fragment.Index < 0 || *fragment.Index >= 64 {
				return out, llm.ErrInvalidResponse
			}
			idx := *fragment.Index
			for len(calls) <= idx {
				calls = append(calls, llm.ToolCall{})
			}
			call := &calls[idx]
			if fragment.ID != "" {
				if call.ID != "" && call.ID != fragment.ID {
					return out, llm.ErrInvalidResponse
				}
				call.ID = fragment.ID
			}
			if fragment.Function.Name != "" {
				if call.Name != "" && call.Name != fragment.Function.Name {
					return out, llm.ErrInvalidResponse
				}
				call.Name = fragment.Function.Name
			}
			call.Arguments = append(call.Arguments, fragment.Function.Arguments...)
			if len(call.Arguments) > 64<<10 {
				return out, llm.ErrInvalidResponse
			}
			if err := yield(llm.Fragment{ToolIndex: &idx, ToolID: fragment.ID, ToolName: fragment.Function.Name, Arguments: fragment.Function.Arguments}); err != nil {
				return out, err
			}
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if err := scanner.Err(); err != nil {
		return out, err
	}
	return out, errors.Join(llm.ErrInvalidResponse, io.ErrUnexpectedEOF)
}
