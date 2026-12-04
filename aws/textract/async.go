package textract

import (
	"context"
	"errors"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/textract"
	"github.com/aws/aws-sdk-go-v2/service/textract/types"
	"github.com/skolldire/go-engine/aws/core"
)

var jobIdentifier = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// JobStatus reports the state returned by Textract.
type JobStatus string

// Job states returned by Textract.
const (
	InProgress     JobStatus = "IN_PROGRESS"
	Succeeded      JobStatus = "SUCCEEDED"
	Failed         JobStatus = "FAILED"
	PartialSuccess JobStatus = "PARTIAL_SUCCESS"
)

// ExpenseSource selects an S3 object and an optional idempotency token.
type ExpenseSource struct {
	Key, VersionID, ClientToken string
}

// StartExpenseAnalysis schedules extraction for a document in the configured bucket.
func (c *Client) StartExpenseAnalysis(ctx context.Context, src ExpenseSource) (string, error) {
	if src.Key == "" || len(src.Key) > 1024 || !utf8.ValidString(src.Key) {
		return "", &ConfigError{Field: "key", Reason: "requires 1 to 1024 bytes of UTF-8"}
	}
	if src.ClientToken != "" && !jobIdentifier.MatchString(src.ClientToken) {
		return "", &ConfigError{Field: "client_token", Reason: "requires 1 to 64 letters, digits, hyphens or underscores"}
	}
	object := &types.S3Object{Bucket: aws.String(c.bucket), Name: aws.String(src.Key)}
	if src.VersionID != "" {
		object.Version = aws.String(src.VersionID)
	}
	input := &sdk.StartExpenseAnalysisInput{DocumentLocation: &types.DocumentLocation{S3Object: object}}
	if src.ClientToken != "" {
		input.ClientRequestToken = aws.String(src.ClientToken)
	}
	out, err := core.Call(ctx, c.session, nil, "start expense analysis", c.bucket, func(ctx context.Context) (*sdk.StartExpenseAnalysisOutput, error) {
		return c.native.StartExpenseAnalysis(ctx, input)
	})
	if err != nil {
		return "", err
	}
	id := aws.ToString(out.JobId)
	if !jobIdentifier.MatchString(id) {
		return "", errors.New("textract: missing or invalid job ID")
	}
	return id, nil
}

// ExpensePage reports status and one page of results. Pass Next as the next cursor.
type ExpensePage struct {
	Status        JobStatus
	Invoices      []Invoice
	Next          string
	DocumentPages int32
}

// GetExpenseAnalysis retrieves one page and its job status.
func (c *Client) GetExpenseAnalysis(ctx context.Context, id, cursor string, limit int32) (ExpensePage, error) {
	if !jobIdentifier.MatchString(id) || len(cursor) > 1024 || limit < 0 || limit > 20 {
		return ExpensePage{}, &ConfigError{Field: "page", Reason: "requires a job ID, cursor up to 1024 bytes, and limit from 0 to 20"}
	}
	input := &sdk.GetExpenseAnalysisInput{JobId: aws.String(id)}
	if cursor != "" {
		input.NextToken = aws.String(cursor)
	}
	if limit > 0 {
		input.MaxResults = aws.Int32(limit)
	}
	out, err := core.CallRead(ctx, c.session, nil, "get expense analysis", id, func(ctx context.Context) (*sdk.GetExpenseAnalysisOutput, error) {
		return c.native.GetExpenseAnalysis(ctx, input)
	})
	if err != nil {
		return ExpensePage{}, err
	}
	page := ExpensePage{Status: JobStatus(out.JobStatus), Invoices: mapExpenses(out.ExpenseDocuments), Next: aws.ToString(out.NextToken)}
	switch page.Status {
	case InProgress, Succeeded, Failed, PartialSuccess:
	default:
		return ExpensePage{}, errors.New("textract: unknown job status")
	}
	if out.DocumentMetadata != nil {
		page.DocumentPages = aws.ToInt32(out.DocumentMetadata.Pages)
	}
	return page, nil
}

// PollOptions bounds local waiting. Context cancellation does not cancel the AWS job.
type PollOptions struct{ Interval, Timeout time.Duration }

// DefaultPollOptions polls every second for at most one minute.
func DefaultPollOptions() PollOptions {
	return PollOptions{Interval: time.Second, Timeout: time.Minute}
}

// WaitExpenseAnalysis waits for the first page of a terminal job.
func (c *Client) WaitExpenseAnalysis(ctx context.Context, id string, opts PollOptions) (ExpensePage, error) {
	if ctx == nil || opts.Interval <= 0 || opts.Timeout <= 0 {
		return ExpensePage{}, &ConfigError{Field: "poll", Reason: "requires a context, positive interval and timeout"}
	}
	ctx, stop := context.WithTimeout(ctx, opts.Timeout)
	defer stop()
	for {
		page, err := c.GetExpenseAnalysis(ctx, id, "", 0)
		if err != nil || page.Status != InProgress {
			return page, err
		}
		timer := time.NewTimer(opts.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ExpensePage{}, ctx.Err()
		case <-timer.C:
		}
	}
}
