package comprehend

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/skolldire/go-engine/aws/core"
)

// PIIEntity describes a detected span. Start and End are service character offsets.
type PIIEntity struct {
	Type       string
	Start, End int32
	Confidence float32
}

// DetectPII identifies PII spans without returning the sensitive substrings.
func (c *Client) DetectPII(ctx context.Context, text string) ([]PIIEntity, error) {
	if len(text) > 100_000 || !utf8.ValidString(text) || strings.TrimSpace(text) == "" {
		return nil, &ConfigError{Field: "text", Reason: "requires nonblank UTF-8 text of at most 100 KB"}
	}
	if c.language != "en" && c.language != "es" {
		return nil, &ConfigError{Field: "language", Reason: "PII detection supports English or Spanish"}
	}
	out, err := core.Call(ctx, c.session, nil, "detect PII", string(c.language), func(ctx context.Context) (*sdk.DetectPiiEntitiesOutput, error) {
		return c.native.DetectPiiEntities(ctx, &sdk.DetectPiiEntitiesInput{LanguageCode: c.language, Text: aws.String(text)})
	})
	if err != nil {
		return nil, err
	}
	return decodePII(out.Entities, utf8.RuneCountInString(text))
}

func decodePII(entities []types.PiiEntity, count int) ([]PIIEntity, error) {
	results := make([]PIIEntity, 0, len(entities))
	for _, item := range entities {
		start, end := aws.ToInt32(item.BeginOffset), aws.ToInt32(item.EndOffset)
		score := aws.ToFloat32(item.Score)
		if item.Type == "" || item.BeginOffset == nil || item.EndOffset == nil || item.Score == nil || start < 0 || end <= start || int(end) > count || score < 0 || score > 1 || math.IsNaN(float64(score)) {
			return nil, ErrInvalidResponse
		}
		results = append(results, PIIEntity{string(item.Type), start, end, score})
	}
	return results, nil
}
