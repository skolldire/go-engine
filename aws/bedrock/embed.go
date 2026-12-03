package bedrock

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/skolldire/go-engine/aws/core"
)

// TitanTextEmbeddingsV2 is the model supported by Embed.
const TitanTextEmbeddingsV2 = "amazon.titan-embed-text-v2:0"

const maxEmbeddingCharacters = 50_000

// EmbeddingDimensions returns the configured output size.
func (c *Client) EmbeddingDimensions() int { return c.cfg.EmbeddingDimensions }

// Embed returns a normalized float vector for one UTF-8 text using Titan V2.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	result, err := c.EmbedText(ctx, text)
	return result.Vector, err
}

// Embedding contains a vector and the model's input token count when available.
type Embedding struct {
	Vector      []float32
	InputTokens *int
}

// EmbedText returns the embedding and usage reported by Titan V2.
func (c *Client) EmbedText(ctx context.Context, text string) (Embedding, error) {
	if c.cfg.ModelID != TitanTextEmbeddingsV2 {
		return Embedding{}, &ConfigError{Field: "model_id", Reason: "Embed requires Titan Text Embeddings V2"}
	}
	if len(text) > maxEmbeddingCharacters*utf8.UTFMax || !utf8.ValidString(text) || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > maxEmbeddingCharacters {
		return Embedding{}, &ConfigError{Field: "text", Reason: "requires nonempty UTF-8 text of at most 50000 characters"}
	}
	body, err := json.Marshal(struct {
		InputText  string `json:"inputText"`
		Dimensions int    `json:"dimensions"`
		Normalize  bool   `json:"normalize"`
	}{InputText: text, Dimensions: c.cfg.EmbeddingDimensions, Normalize: true})
	if err != nil {
		return Embedding{}, err
	}
	out, err := core.Call(ctx, c.session, nil, "embed text", c.cfg.ModelID, func(ctx context.Context) (*sdk.InvokeModelOutput, error) {
		return c.native.InvokeModel(ctx, &sdk.InvokeModelInput{
			ModelId: aws.String(c.cfg.ModelID), ContentType: aws.String("application/json"),
			Accept: aws.String("application/json"), Body: body,
		})
	})
	if err != nil {
		return Embedding{}, err
	}
	return decodeEmbedding(out.Body, c.cfg.EmbeddingDimensions)
}

func decodeEmbedding(body []byte, dimensions int) (Embedding, error) {
	var response struct {
		Embedding   []*float32 `json:"embedding"`
		InputTokens *int       `json:"inputTextTokenCount"`
	}
	if len(body) > maxInputBytes || json.Unmarshal(body, &response) != nil || len(response.Embedding) != dimensions {
		return Embedding{}, ErrInvalidResponse
	}
	vector := make([]float32, dimensions)
	for i, value := range response.Embedding {
		if value == nil {
			return Embedding{}, ErrInvalidResponse
		}
		vector[i] = *value
	}
	return Embedding{Vector: vector, InputTokens: response.InputTokens}, nil
}
