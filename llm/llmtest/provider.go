// Package llmtest provides a recording provider for consumer tests.
package llmtest

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	"github.com/skolldire/go-engine/llm"
)

// Replies specifies the responses used by a fake provider.
type Replies struct {
	StructuredSummary llm.Summary
	Turn              llm.TurnResult
	Fragments         []llm.Fragment
	JSON              json.RawMessage
	Chat              llm.ChatResponse
	Chunks            []string
	Embeddings        llm.EmbeddingResponse
	Err               error
}

// Calls contains requests grouped by method in arrival order.
type Calls struct {
	StructuredWithUsage []StructuredCall
	Turns, TurnStreams  []llm.TurnRequest
	Structured          []llm.Input
	Chat                []llm.ChatRequest
	Stream              []llm.ChatRequest
	Embeddings          []llm.EmbeddingRequest
}

// Provider records calls and returns the responses configured by the test.
type Provider struct {
	replies Replies
	mu      sync.Mutex
	calls   Calls
}

var _ llm.Provider = (*Provider)(nil)
var _ llm.ChatProvider = (*Provider)(nil)
var _ llm.Embedder = (*Provider)(nil)

// New copies the responses into a concurrent-safe fake.
func New(replies Replies) *Provider {
	replies.StructuredSummary = copySummary(replies.StructuredSummary)
	replies.Turn = copyResult(replies.Turn)
	replies.Fragments = copyFragments(replies.Fragments)
	replies.JSON = slices.Clone(replies.JSON)
	replies.Chat.Summary = copySummary(replies.Chat.Summary)
	replies.Chunks = slices.Clone(replies.Chunks)
	replies.Embeddings = copyEmbeddings(replies.Embeddings)
	return &Provider{replies: replies}
}

// Converse records a structured request and returns the configured JSON.
func (p *Provider) Converse(ctx context.Context, in llm.Input) (json.RawMessage, error) {
	if ctx == nil {
		return nil, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	in.Schema = slices.Clone(in.Schema)
	p.mu.Lock()
	p.calls.Structured = append(p.calls.Structured, in)
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return slices.Clone(p.replies.JSON), p.replies.Err
}

// Chat records the request and returns the configured text and usage.
func (p *Provider) Chat(ctx context.Context, req llm.ChatRequest) (llm.ChatResponse, error) {
	if ctx == nil {
		return llm.ChatResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	p.mu.Lock()
	p.calls.Chat = append(p.calls.Chat, copyRequest(req))
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return llm.ChatResponse{}, err
	}
	out := p.replies.Chat
	out.Summary = copySummary(out.Summary)
	return out, p.replies.Err
}

// Stream records the request and emits configured text chunks in order.
func (p *Provider) Stream(ctx context.Context, req llm.ChatRequest, yield func(string) error) (llm.Summary, error) {
	if ctx == nil || yield == nil {
		return llm.Summary{}, &llm.ConfigError{Field: "stream", Reason: "requires a context and a text callback"}
	}
	p.mu.Lock()
	p.calls.Stream = append(p.calls.Stream, copyRequest(req))
	p.mu.Unlock()
	for _, fragment := range p.replies.Chunks {
		if err := ctx.Err(); err != nil {
			return llm.Summary{}, err
		}
		if fragment != "" {
			if err := yield(fragment); err != nil {
				return llm.Summary{}, err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return llm.Summary{}, err
	}
	return copySummary(p.replies.Chat.Summary), p.replies.Err
}

// Calls returns a copy of the recorded request history.
func (p *Provider) Calls() Calls {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := Calls{Structured: slices.Clone(p.calls.Structured), Chat: slices.Clone(p.calls.Chat), Stream: slices.Clone(p.calls.Stream), Embeddings: slices.Clone(p.calls.Embeddings)}
	out.StructuredWithUsage = slices.Clone(p.calls.StructuredWithUsage)
	for i := range out.StructuredWithUsage {
		call := &out.StructuredWithUsage[i]
		call.Input.Schema = slices.Clone(call.Input.Schema)
		call.Options = copyOptions(call.Options)
	}
	out.Turns = slices.Clone(p.calls.Turns)
	for i := range out.Turns {
		out.Turns[i] = copyTurn(out.Turns[i])
	}
	out.TurnStreams = slices.Clone(p.calls.TurnStreams)
	for i := range out.TurnStreams {
		out.TurnStreams[i] = copyTurn(out.TurnStreams[i])
	}

	for i := range out.Structured {
		out.Structured[i].Schema = slices.Clone(out.Structured[i].Schema)
	}
	for i := range out.Chat {
		out.Chat[i] = copyRequest(out.Chat[i])
	}
	for i := range out.Stream {
		out.Stream[i] = copyRequest(out.Stream[i])
	}
	for i := range out.Embeddings {
		out.Embeddings[i].Texts = slices.Clone(out.Embeddings[i].Texts)
	}
	return out
}

func copyRequest(in llm.ChatRequest) llm.ChatRequest {
	in.Messages = slices.Clone(in.Messages)
	if in.Temperature != nil {
		t := *in.Temperature
		in.Temperature = &t
	}
	return in
}

func copySummary(in llm.Summary) llm.Summary {
	if in.Usage != nil {
		usage := *in.Usage
		in.Usage = &usage
	}
	return in
}

// Embed records the batch and returns configured vectors.
func (p *Provider) Embed(ctx context.Context, req llm.EmbeddingRequest) (llm.EmbeddingResponse, error) {
	if ctx == nil {
		return llm.EmbeddingResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	p.mu.Lock()
	p.calls.Embeddings = append(p.calls.Embeddings, llm.EmbeddingRequest{Texts: slices.Clone(req.Texts)})
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return llm.EmbeddingResponse{}, err
	}
	return copyEmbeddings(p.replies.Embeddings), p.replies.Err
}

func copyEmbeddings(in llm.EmbeddingResponse) llm.EmbeddingResponse {
	in.Vectors = slices.Clone(in.Vectors)
	for i := range in.Vectors {
		in.Vectors[i] = slices.Clone(in.Vectors[i])
	}
	in.Usage = copySummary(llm.Summary{Usage: in.Usage}).Usage
	return in
}
