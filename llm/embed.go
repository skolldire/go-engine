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
