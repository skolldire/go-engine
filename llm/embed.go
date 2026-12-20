package llm

import (
	"context"
	"strings"
	"unicode/utf8"
)

// EmbeddingRequest is a batch of texts whose order is preserved in the response.
type EmbeddingRequest struct {
	Texts []string
}

// Validate checks batch size and UTF-8 text before a provider is called.
func (r EmbeddingRequest) Validate() error {
	if len(r.Texts) == 0 || len(r.Texts) > 128 {
		return &ConfigError{"texts", "requires 1 to 128 inputs"}
	}
	remaining := 64 << 10
	for _, text := range r.Texts {
		if !utf8.ValidString(text) || strings.TrimSpace(text) == "" || len(text) > remaining || utf8.RuneCountInString(text) > 50_000 {
			return &ConfigError{"texts", "requires nonempty UTF-8 inputs of at most 50000 characters and 64 KiB total"}
		}
		remaining -= len(text)
	}
	return nil
}

// EmbeddingResponse contains one vector per input and usage when available.
type EmbeddingResponse struct {
	Vectors [][]float32
	Model   string
	Usage   *Usage
}

// Embedder encodes a batch of texts for semantic search and retrieval.
type Embedder interface {
	Embed(context.Context, EmbeddingRequest) (EmbeddingResponse, error)
}

// EmbeddingItem records the outcome of one independent request.
// Usage is nil when the provider did not report consumption.
type EmbeddingItem struct {
	Index  int
	Vector []float32
	Model  string
	Usage  *Usage
	Err    error
}

// EmbedIndividually opts into one call per input. The result preserves input
// order, including failed items. Request validation and cancellation are
// batch errors. On cancellation unstarted items carry the context error.
// It never retries. Prefer Embed for providers with native batching.
func EmbedIndividually(ctx context.Context, provider Embedder, req EmbeddingRequest) ([]EmbeddingItem, error) {
	if ctx == nil || provider == nil {
		return nil, &ConfigError{"embedding", "requires context and provider"}
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	items := make([]EmbeddingItem, len(req.Texts))
	for i, text := range req.Texts {
		item := &items[i]
		item.Index = i
		if err := ctx.Err(); err != nil {
			item.Err = err
			continue
		}
		result, err := provider.Embed(ctx, EmbeddingRequest{Texts: []string{text}})
		item.Model, item.Usage, item.Err = result.Model, result.Usage, err
		if err != nil {
			continue
		}
		if len(result.Vectors) != 1 || len(result.Vectors[0]) == 0 {
			item.Err = ErrInvalidResponse
			continue
		}
		item.Vector = result.Vectors[0]
	}
	return items, ctx.Err()
}
