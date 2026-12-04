package rekognition

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ModerationLabel describes the service taxonomy and confidence percentage.
type ModerationLabel struct {
	Name, Parent string
	Confidence   float32
	Level        *int32
}

// DetectModerationLabels scores the image at key, optionally pinned to an S3 version.
func (c *Client) DetectModerationLabels(ctx context.Context, key, version string) ([]ModerationLabel, error) {
	if key == "" || len(key) > 1024 || !utf8.ValidString(key) {
		return nil, &ConfigError{Field: "key", Reason: "must contain 1 to 1024 bytes of UTF-8"}
	}
	object := &types.S3Object{Bucket: aws.String(c.cfg.Bucket), Name: aws.String(key)}
	if version != "" {
		object.Version = aws.String(version)
	}
	out, err := core.Call(ctx, c.session, nil, "detect moderation labels", c.cfg.Bucket, func(ctx context.Context) (*sdk.DetectModerationLabelsOutput, error) {
		return c.native.DetectModerationLabels(ctx, &sdk.DetectModerationLabelsInput{Image: &types.Image{S3Object: object}, MinConfidence: aws.Float32(c.cfg.MinConfidence)})
	})
	if err != nil {
		return nil, err
	}
	return mapModeration(out.ModerationLabels)
}

func mapModeration(labels []types.ModerationLabel) ([]ModerationLabel, error) {
	results := make([]ModerationLabel, 0, len(labels))
	for _, item := range labels {
		if strings.TrimSpace(aws.ToString(item.Name)) == "" || item.Confidence == nil || !validConfidence(*item.Confidence) {
			return nil, ErrInvalidResponse
		}
		results = append(results, ModerationLabel{aws.ToString(item.Name), aws.ToString(item.ParentName), *item.Confidence, item.TaxonomyLevel})
	}
	return results, nil
}
