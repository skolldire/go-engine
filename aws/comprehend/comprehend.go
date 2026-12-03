// Package comprehend analyzes the sentiment of UTF-8 text with Amazon Comprehend.
package comprehend

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidResponse means Comprehend returned an unknown sentiment or invalid scores.
var ErrInvalidResponse = errors.New("aws/comprehend: invalid sentiment response")

// ConfigError describes invalid settings or operation input.
type ConfigError = core.ConfigError

// MaxTextBytes is the UTF-8 byte limit for DetectSentiment.
const MaxTextBytes = 5 << 10

// Config selects the language of the input text.
type Config struct {
	Language string `mapstructure:"language"`
}

// DefaultConfig selects English.
func DefaultConfig() Config { return Config{Language: "en"} }

// Validate checks that the language is supported by DetectSentiment.
func (cfg Config) Validate() error {
	switch cfg.Language {
	case "en", "es", "fr", "de", "it", "pt", "ar", "hi", "ja", "ko", "zh", "zh-TW":
		return nil
	default:
		return &ConfigError{Field: "language", Reason: "requires a supported sentiment language code"}
	}
}

// Sentiment is the predominant sentiment returned by Comprehend.
type Sentiment string

const (
	// Positive indicates a positive sentiment.
	Positive Sentiment = "POSITIVE"
	// Negative indicates a negative sentiment.
	Negative Sentiment = "NEGATIVE"
	// Neutral indicates a neutral sentiment.
	Neutral Sentiment = "NEUTRAL"
	// Mixed indicates a mixture of sentiments.
	Mixed Sentiment = "MIXED"
)

// Scores contains the confidence in each sentiment on the 0 to 1 scale.
type Scores struct {
	Positive float32 `json:"positive"`
	Negative float32 `json:"negative"`
	Neutral  float32 `json:"neutral"`
	Mixed    float32 `json:"mixed"`
}

// Result combines the predominant sentiment and all four confidence scores.
type Result struct {
	Sentiment Sentiment `json:"sentiment"`
	Scores    Scores    `json:"scores"`
}

// Client analyzes text in a configured language.
type Client struct {
	session  *core.Session
	native   *sdk.Client
	language types.LanguageCode
}

// New constructs a client without contacting AWS.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), language: types.LanguageCode(cfg.Language)}, nil
}

// Raw returns the native client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

func validateText(text string) error {
	if len(text) > MaxTextBytes || !utf8.ValidString(text) || strings.TrimSpace(text) == "" {
		return &ConfigError{Field: "text", Reason: "requires nonblank UTF-8 text of at most 5 KiB"}
	}
	return nil
}

// DetectSentiment returns the predominant sentiment and all its confidence scores.
func (c *Client) DetectSentiment(ctx context.Context, text string) (Result, error) {
	if err := validateText(text); err != nil {
		return Result{}, err
	}
	output, err := core.Call(ctx, c.session, nil, "detect sentiment", string(c.language), func(ctx context.Context) (*sdk.DetectSentimentOutput, error) {
		return c.native.DetectSentiment(ctx, &sdk.DetectSentimentInput{LanguageCode: c.language, Text: aws.String(text)})
	})
	if err != nil {
		var invalid *types.InvalidRequestException
		var large *types.TextSizeLimitExceededException
		var language *types.UnsupportedLanguageException
		if errors.As(err, &invalid) || errors.As(err, &large) || errors.As(err, &language) {
			return Result{}, fmt.Errorf("%w: %w", core.ErrInvalidInput, err)
		}
		return Result{}, err
	}
	return decode(output)
}

func decode(output *sdk.DetectSentimentOutput) (Result, error) {
	sentiment := Sentiment(output.Sentiment)
	switch sentiment {
	case Positive, Negative, Neutral, Mixed:
	default:
		return Result{}, ErrInvalidResponse
	}
	s := output.SentimentScore
	if s == nil {
		return Result{}, ErrInvalidResponse
	}
	for _, value := range []*float32{s.Positive, s.Negative, s.Neutral, s.Mixed} {
		if value == nil || *value < 0 || *value > 1 || math.IsNaN(float64(*value)) {
			return Result{}, ErrInvalidResponse
		}
	}
	return Result{Sentiment: sentiment, Scores: Scores{Positive: *s.Positive, Negative: *s.Negative, Neutral: *s.Neutral, Mixed: *s.Mixed}}, nil
}
