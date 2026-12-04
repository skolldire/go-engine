package openai

import (
	"context"
	"encoding/json"
	"io"

	"github.com/skolldire/go-engine/llm"
)

var _ llm.Embedder = (*Client)(nil)

const embeddingResponseLimit = 32 << 20

// Embed sends the whole batch to the configured embeddings endpoint.
func (c *Client) Embed(ctx context.Context, in llm.EmbeddingRequest) (llm.EmbeddingResponse, error) {
	if ctx == nil {
		return llm.EmbeddingResponse{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if c.cfg.EmbeddingEndpoint == "" || c.cfg.EmbeddingModel == "" {
		return llm.EmbeddingResponse{}, &llm.ConfigError{Field: "embeddings", Reason: "requires an embedding endpoint and model or deployment"}
	}
	if err := in.Validate(); err != nil {
		return llm.EmbeddingResponse{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	request := struct {
		Model    string   `json:"model"`
		Input    []string `json:"input"`
		Encoding string   `json:"encoding_format"`
	}{Model: c.cfg.EmbeddingModel, Input: in.Texts, Encoding: "float"}
	res, err := c.post(ctx, c.cfg.EmbeddingEndpoint, request)
	if err != nil {
		return llm.EmbeddingResponse{}, err
	}
	defer func() { _ = res.Body.Close() }()
	return readEmbeddings(res.Body, c.cfg.EmbeddingModel, len(in.Texts))
}

func readEmbeddings(body io.Reader, model string, size int) (llm.EmbeddingResponse, error) {
	raw, err := io.ReadAll(io.LimitReader(body, embeddingResponseLimit+1))
	if err != nil {
		return llm.EmbeddingResponse{}, err
	}
	var out struct {
		Model string `json:"model"`
		Data  []struct {
			Index  *int       `json:"index"`
			Vector []*float32 `json:"embedding"`
		} `json:"data"`
		Usage *struct {
			Input int `json:"prompt_tokens"`
			Total int `json:"total_tokens"`
		} `json:"usage"`
	}
	if len(raw) > embeddingResponseLimit || json.Unmarshal(raw, &out) != nil || len(out.Data) != size || size == 0 {
		return llm.EmbeddingResponse{}, llm.ErrInvalidResponse
	}
	dimensions := len(out.Data[0].Vector)
	if dimensions == 0 {
		return llm.EmbeddingResponse{}, llm.ErrInvalidResponse
	}
	result := llm.EmbeddingResponse{Model: model, Vectors: make([][]float32, size)}
	for _, item := range out.Data {
		if item.Index == nil || *item.Index < 0 || *item.Index >= size || result.Vectors[*item.Index] != nil || len(item.Vector) != dimensions {
			return llm.EmbeddingResponse{}, llm.ErrInvalidResponse
		}
		vector := make([]float32, dimensions)
		for i, value := range item.Vector {
			if value == nil {
				return llm.EmbeddingResponse{}, llm.ErrInvalidResponse
			}
			vector[i] = *value
		}
		result.Vectors[*item.Index] = vector
	}
	if out.Model != "" {
		result.Model = out.Model
	}
	if out.Usage != nil {
		result.Usage = &llm.Usage{InputTokens: out.Usage.Input, TotalTokens: out.Usage.Total}
	}
	return result, nil
}
