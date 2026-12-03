package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrRangeNotSatisfiable means S3 could not serve the requested byte range.
var ErrRangeNotSatisfiable = errors.New("byte range not satisfiable")

// ByteRange selects bytes starting at the zero-based offset Start.
// End is inclusive. A nil End selects through the end of the object.
type ByteRange struct {
	Start int64
	End   *int64
}

// Streamer is the application port for streaming object downloads.
type Streamer interface {
	Open(context.Context, string, *ByteRange) (*Download, error)
}

// Download holds an open object body and its response metadata.
type Download struct {
	Body         io.ReadCloser
	Size         int64  // Bytes in this response, or -1 if unknown.
	ContentRange string // The S3 Content-Range header, empty for a full download.
}

// Open streams an object or a single byte range. Pass nil for the full object.
// The caller must close the body. The caller's context and session timeout
// govern the stream until it closes. MaxObjectBytes applies to buffered Get.
func (c *Client) Open(ctx context.Context, key string, span *ByteRange) (*Download, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	input := &s3.GetObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key)}
	if span != nil {
		if span.Start < 0 || (span.End != nil && *span.End < span.Start) {
			return nil, &ConfigError{Field: "Range", Reason: "requires a nonnegative start and an end at or after start"}
		}
		value := fmt.Sprintf("bytes=%d-", span.Start)
		if span.End != nil {
			value += fmt.Sprint(*span.End)
		}
		input.Range = &value
	}
	download, err := core.CallRead(ctx, c.session, c.deps.Wrap, "open object", key, func(attempt context.Context) (*Download, error) {
		// The middleware context only controls opening the response. The stream
		// keeps its own deadline and remains tied to the caller after that.
		stream, cancel := context.WithTimeout(ctx, c.session.Timeout())
		stop := context.AfterFunc(attempt, cancel)
		out, err := c.native.GetObject(stream, input)
		stop()
		if err != nil {
			cancel()
			var code interface{ ErrorCode() string }
			var status interface{ HTTPStatusCode() int }
			if (errors.As(err, &code) && code.ErrorCode() == "InvalidRange") ||
				(errors.As(err, &status) && status.HTTPStatusCode() == http.StatusRequestedRangeNotSatisfiable) {
				return nil, errors.Join(ErrRangeNotSatisfiable, err)
			}
			return nil, err
		}
		body := &downloadBody{ReadCloser: out.Body, cancel: cancel}
		contentRange := aws.ToString(out.ContentRange)
		if input.Range != nil && contentRange == "" {
			return nil, errors.Join(errors.New("S3 response missing Content-Range"), body.Close())
		}
		size := int64(-1)
		if out.ContentLength != nil {
			size = *out.ContentLength
		}
		return &Download{Body: body, Size: size, ContentRange: contentRange}, nil
	})
	if err != nil && download != nil {
		return nil, errors.Join(err, download.Body.Close())
	}
	return download, err
}

type downloadBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *downloadBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}
