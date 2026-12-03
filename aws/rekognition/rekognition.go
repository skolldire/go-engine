// Package rekognition detects typed image labels from objects stored in Amazon S3.
package rekognition

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidImage indicates that Rekognition could not process the image format or size.
var ErrInvalidImage = errors.New("aws/rekognition: unsupported or oversized image")

// ErrInvalidResponse means a returned label is missing its name or valid confidence.
var ErrInvalidResponse = errors.New("aws/rekognition: invalid label response")

// MaxImageBytes is the DetectLabels size limit for images referenced in S3.
const MaxImageBytes = 15 << 20

// ConfigError describes invalid settings or operation input.
type ConfigError = core.ConfigError

// Config identifies the S3 bucket holding the images.
type Config struct {
	Bucket        string  `mapstructure:"bucket"`
	MinConfidence float32 `mapstructure:"min_confidence"`
}

// DefaultConfig sets the minimum label confidence to 55 percent.
func DefaultConfig() Config { return Config{MinConfidence: 55} }

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

// Validate checks the bucket name.
func (cfg Config) Validate() error {
	if !bucketName.MatchString(cfg.Bucket) || strings.Contains(cfg.Bucket, "..") || net.ParseIP(cfg.Bucket) != nil {
		return &ConfigError{Field: "bucket", Reason: "must be a valid S3 bucket name"}
	}
	if !validConfidence(cfg.MinConfidence) {
		return &ConfigError{Field: "min_confidence", Reason: "must be between 0 and 100"}
	}
	return nil
}

// Client detects labels in one configured bucket.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
}

// New constructs a client without making requests to AWS.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg}, nil
}

// Raw returns the native Rekognition client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Bucket returns the source bucket name for composition with an uploader.
func (c *Client) Bucket() string { return c.cfg.Bucket }

// Label is one detected label and its confidence as a percentage.
type Label struct {
	Name       string  `json:"name"`
	Confidence float32 `json:"confidence"`
}

// DetectLabels returns the general labels detected in the named S3 object.
func (c *Client) DetectLabels(ctx context.Context, key string) ([]Label, error) {
	if key == "" || len(key) > 1024 || !utf8.ValidString(key) {
		return nil, &ConfigError{Field: "key", Reason: "must contain 1 to 1024 bytes of UTF-8"}
	}
	result, err := core.Call(ctx, c.session, nil, "detect labels", c.cfg.Bucket, func(ctx context.Context) (*sdk.DetectLabelsOutput, error) {
		return c.native.DetectLabels(ctx, &sdk.DetectLabelsInput{
			Image:         &types.Image{S3Object: &types.S3Object{Bucket: aws.String(c.cfg.Bucket), Name: aws.String(key)}},
			Features:      []types.DetectLabelsFeatureName{types.DetectLabelsFeatureNameGeneralLabels},
			MinConfidence: aws.Float32(c.cfg.MinConfidence),
		})
	})
	if err != nil {
		var unsupported *types.InvalidImageFormatException
		var large *types.ImageTooLargeException
		if errors.As(err, &unsupported) || errors.As(err, &large) {
			return nil, fmt.Errorf("%w: %w", ErrInvalidImage, err)
		}
		return nil, err
	}
	return mapLabels(result.Labels)
}

func validConfidence(value float32) bool {
	return value >= 0 && value <= 100 && !math.IsNaN(float64(value))
}

func mapLabels(source []types.Label) ([]Label, error) {
	labels := make([]Label, 0, len(source))
	for _, value := range source {
		name := aws.ToString(value.Name)
		if strings.TrimSpace(name) == "" || value.Confidence == nil || !validConfidence(*value.Confidence) {
			return nil, ErrInvalidResponse
		}
		labels = append(labels, Label{Name: name, Confidence: *value.Confidence})
	}
	return labels, nil
}
