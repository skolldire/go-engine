package openai

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/skolldire/go-engine/llm"
)

type chatRequest struct {
	Model       string         `json:"model"`
	Messages    []message      `json:"messages"`
	MaxTokens   int32          `json:"max_completion_tokens,omitempty"`
	Temperature *float64       `json:"temperature,omitempty"`
	Stream      bool           `json:"stream,omitempty"`
	Options     *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type chatOutput struct {
	Model string `json:"model"`
	Usage *struct {
		Input  int `json:"prompt_tokens"`
		Output int `json:"completion_tokens"`
		Total  int `json:"total_tokens"`
	} `json:"usage"`
	Choices []struct {
		Finish  string      `json:"finish_reason"`
		Message chatContent `json:"message"`
		Delta   chatContent `json:"delta"`
	} `json:"choices"`
}

type chatContent struct {
	Text    string `json:"content"`
	Refusal string `json:"refusal"`
}

func (o chatOutput) update(summary *llm.Summary) {
	if o.Model != "" {
		summary.Model = o.Model
	}
	if o.Usage != nil {
		summary.Usage = &llm.Usage{InputTokens: o.Usage.Input, OutputTokens: o.Usage.Output, TotalTokens: o.Usage.Total}
	}
	if len(o.Choices) == 1 && o.Choices[0].Finish != "" {
		summary.FinishReason = o.Choices[0].Finish
	}
}

func (c *Client) chatRequest(in llm.ChatRequest) chatRequest {
	out := chatRequest{Model: c.cfg.Model, MaxTokens: in.MaxTokens, Temperature: in.Temperature, Messages: make([]message, 0, len(in.Messages))}
	for _, msg := range in.Messages {
		out.Messages = append(out.Messages, message{Role: string(msg.Role), Content: msg.Text})
	}
	return out
}

// Chat returns the assistant's text and reported usage.
func (c *Client) Chat(ctx context.Context, in llm.ChatRequest) (llm.ChatResponse, error) {
	if ctx == nil {
		return llm.ChatResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := c.validateChat(); err != nil {
		return llm.ChatResponse{}, err
	}
	if err := in.Validate(); err != nil {
		return llm.ChatResponse{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	res, err := c.post(ctx, c.cfg.Endpoint, c.chatRequest(in))
	if err != nil {
		return llm.ChatResponse{}, err
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, responseLimit+1))
	if err != nil {
		return llm.ChatResponse{}, err
	}
	var out chatOutput
	if len(body) > responseLimit || json.Unmarshal(body, &out) != nil || len(out.Choices) != 1 ||
		out.Choices[0].Message.Refusal != "" || out.Choices[0].Finish == "" {
		return llm.ChatResponse{}, llm.ErrInvalidResponse
	}
	result := llm.ChatResponse{Text: out.Choices[0].Message.Text, Summary: llm.Summary{Model: c.cfg.Model}}
	out.update(&result.Summary)
	return result, nil
}

// Stream delivers text chunks as they arrive and returns final usage if reported.
func (c *Client) Stream(ctx context.Context, in llm.ChatRequest, yield func(string) error) (llm.Summary, error) {
	if ctx == nil || yield == nil {
		return llm.Summary{}, &llm.ConfigError{Field: "stream", Reason: "requires a context and a text callback"}
	}
	if err := c.validateChat(); err != nil {
		return llm.Summary{}, err
	}
	if err := in.Validate(); err != nil {
		return llm.Summary{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	request := c.chatRequest(in)
	request.Stream, request.Options = true, &streamOptions{IncludeUsage: true}
	res, err := c.post(ctx, c.cfg.Endpoint, request)
	if err != nil {
		return llm.Summary{}, err
	}
	defer func() { _ = res.Body.Close() }()
	return readStream(res.Body, c.cfg.Model, yield)
}

func readStream(body io.Reader, model string, yield func(string) error) (llm.Summary, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), responseLimit)
	summary := llm.Summary{Model: model}
	var data strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if field, ok := strings.CutPrefix(line, "data:"); ok {
			if data.Len()+len(field) >= responseLimit {
				return summary, llm.ErrInvalidResponse
			}
			if data.Len() != 0 {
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
			if summary.FinishReason == "" {
				return summary, llm.ErrInvalidResponse
			}
			return summary, nil
		}
		var chunk chatOutput
		if json.Unmarshal([]byte(event), &chunk) != nil || len(chunk.Choices) > 1 {
			return summary, llm.ErrInvalidResponse
		}
		chunk.update(&summary)
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		if delta.Refusal != "" {
			return summary, llm.ErrInvalidResponse
		}
		if delta.Text != "" {
			if err := yield(delta.Text); err != nil {
				return summary, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return summary, err
	}
	return summary, errors.Join(llm.ErrInvalidResponse, io.ErrUnexpectedEOF)
}
