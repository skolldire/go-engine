package bedrock

import (
	"context"
	"fmt"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/llm"
)

var _ llm.Embedder = (*Client)(nil)

// Embed generates the batch in order using Titan V2's single-input operation.
func (c *Client) Embed(ctx context.Context, in llm.EmbeddingRequest) (llm.EmbeddingResponse, error) {
	if ctx == nil {
		return llm.EmbeddingResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := in.Validate(); err != nil {
		return llm.EmbeddingResponse{}, err
	}
	result := llm.EmbeddingResponse{
		Model: awsbedrock.TitanTextEmbeddingsV2, Vectors: make([][]float32, len(in.Texts)),
	}
	var total int
	usageAvailable := true
	for i, text := range in.Texts {
		if err := ctx.Err(); err != nil {
			return llm.EmbeddingResponse{}, err
		}
		if err := c.check(Embed, 0); err != nil {
			return llm.EmbeddingResponse{}, err
		}
		embedding, err := c.aws.EmbedText(ctx, text)
		if err != nil {
			return llm.EmbeddingResponse{}, fmt.Errorf("embedding %d: %w", i, conversationError(err))
		}
		result.Vectors[i] = embedding.Vector
		if embedding.InputTokens == nil {
			usageAvailable = false
		} else {
			total += *embedding.InputTokens
		}
	}
	if usageAvailable {
		result.Usage = &llm.Usage{InputTokens: total, TotalTokens: total}
	}
	return result, nil
}
