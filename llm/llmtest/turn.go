package llmtest

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/skolldire/go-engine/llm"
)

var _ llm.StructuredProvider = (*Provider)(nil)
var _ llm.TurnProvider = (*Provider)(nil)

// StructuredCall records input and options from ConverseStructured.
type StructuredCall struct {
	Input   llm.Input
	Options llm.GenerationOptions
}

func copyOptions(in llm.GenerationOptions) llm.GenerationOptions {
	if in.MaxTokens != nil {
		v := *in.MaxTokens
		in.MaxTokens = &v
	}
	if in.Temperature != nil {
		v := *in.Temperature
		in.Temperature = &v
	}
	return in
}

func copyCalls(in []llm.ToolCall) []llm.ToolCall {
	out := slices.Clone(in)
	for i := range out {
		out[i].Arguments = slices.Clone(out[i].Arguments)
	}
	return out
}

func copyFragments(in []llm.Fragment) []llm.Fragment {
	out := slices.Clone(in)
	for i := range out {
		if out[i].ToolIndex != nil {
			v := *out[i].ToolIndex
			out[i].ToolIndex = &v
		}
	}
	return out
}

func copyTurn(in llm.TurnRequest) llm.TurnRequest {
	in.Options = copyOptions(in.Options)
	in.Tools = slices.Clone(in.Tools)
	for i := range in.Tools {
		in.Tools[i].Schema = slices.Clone(in.Tools[i].Schema)
	}
	in.Turns = slices.Clone(in.Turns)
	for i := range in.Turns {
		turn := &in.Turns[i]
		turn.Calls = copyCalls(turn.Calls)
		turn.Parts = slices.Clone(turn.Parts)
		for i := range turn.Parts {
			turn.Parts[i].Data = slices.Clone(turn.Parts[i].Data)
		}
	}
	return in
}

func copyResult(out llm.TurnResult) llm.TurnResult {
	out.Summary = copySummary(out.Summary)
	out.Calls = copyCalls(out.Calls)
	return out
}

// ConverseStructured records a structured request and returns configured metadata.
func (p *Provider) ConverseStructured(ctx context.Context, in llm.Input, opts llm.GenerationOptions) (json.RawMessage, llm.Summary, error) {
	in.Schema = slices.Clone(in.Schema)
	if ctx == nil {
		return nil, llm.Summary{}, llm.ErrInvalidInput
	}
	p.mu.Lock()
	p.calls.StructuredWithUsage = append(p.calls.StructuredWithUsage, StructuredCall{in, copyOptions(opts)})
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, llm.Summary{}, err
	}
	return slices.Clone(p.replies.JSON), copySummary(p.replies.StructuredSummary), p.replies.Err
}

// CompleteTurn returns a configured multimodal or tool-enabled response.
func (p *Provider) CompleteTurn(ctx context.Context, in llm.TurnRequest) (llm.TurnResult, error) {
	if ctx == nil {
		return llm.TurnResult{}, llm.ErrInvalidInput
	}
	p.mu.Lock()
	p.calls.Turns = append(p.calls.Turns, copyTurn(in))
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return llm.TurnResult{}, err
	}
	return copyResult(p.replies.Turn), p.replies.Err
}

// StreamTurn emits configured fragments before returning the final response.
func (p *Provider) StreamTurn(ctx context.Context, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	if ctx == nil || yield == nil {
		return llm.TurnResult{}, llm.ErrInvalidInput
	}
	p.mu.Lock()
	p.calls.TurnStreams = append(p.calls.TurnStreams, copyTurn(in))
	p.mu.Unlock()
	for _, part := range copyFragments(p.replies.Fragments) {
		if err := ctx.Err(); err != nil {
			return llm.TurnResult{}, err
		}
		if err := yield(part); err != nil {
			return llm.TurnResult{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return llm.TurnResult{}, err
	}
	return copyResult(p.replies.Turn), p.replies.Err
}
