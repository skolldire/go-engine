// Package textract extracts typed invoice data from documents stored in Amazon S3.
package textract

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/textract"
	"github.com/aws/aws-sdk-go-v2/service/textract/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidDocument means Textract could not read the format or size of the document.
var ErrInvalidDocument = errors.New("aws/textract: unreadable, unsupported or oversized document")

// MaxDocumentBytes is the synchronous AnalyzeExpense document size limit.
const MaxDocumentBytes = 10 << 20

// ConfigError describes invalid settings or operation input.
type ConfigError = core.ConfigError

// Config identifies the S3 bucket holding the invoices.
type Config struct {
	Bucket string `mapstructure:"bucket"`
}

// DefaultConfig leaves the S3 bucket for the caller to select.
func DefaultConfig() Config { return Config{} }

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

// Validate checks the bucket name.
func (cfg Config) Validate() error {
	if !bucketName.MatchString(cfg.Bucket) || strings.Contains(cfg.Bucket, "..") || net.ParseIP(cfg.Bucket) != nil {
		return &ConfigError{Field: "bucket", Reason: "must be a valid S3 bucket name"}
	}
	return nil
}

// Client analyzes invoices in one configured bucket.
type Client struct {
	session *core.Session
	native  *sdk.Client
	bucket  string
}

// New constructs a client without making requests to AWS.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), bucket: cfg.Bucket}, nil
}

// Raw returns the native Textract client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Bucket returns the source bucket name for composition with an uploader.
func (c *Client) Bucket() string { return c.bucket }

// AnalyzeExpense reads the S3 object and returns the invoices in service order.
func (c *Client) AnalyzeExpense(ctx context.Context, key string) ([]Invoice, error) {
	if key == "" || len(key) > 1024 || !utf8.ValidString(key) {
		return nil, &ConfigError{Field: "key", Reason: "must contain 1 to 1024 bytes of UTF-8"}
	}
	result, err := core.Call(ctx, c.session, nil, "analyze expense", c.bucket, func(ctx context.Context) (*sdk.AnalyzeExpenseOutput, error) {
		return c.native.AnalyzeExpense(ctx, &sdk.AnalyzeExpenseInput{Document: &types.Document{
			S3Object: &types.S3Object{Bucket: aws.String(c.bucket), Name: aws.String(key)},
		}})
	})
	if err != nil {
		var bad *types.BadDocumentException
		var unsupported *types.UnsupportedDocumentException
		var large *types.DocumentTooLargeException
		if errors.As(err, &bad) || errors.As(err, &unsupported) || errors.As(err, &large) {
			return nil, fmt.Errorf("%w: %w", ErrInvalidDocument, err)
		}
		return nil, err
	}
	return mapExpenses(result.ExpenseDocuments), nil
}
