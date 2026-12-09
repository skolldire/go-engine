package storage

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ConditionalStorage supports create-only writes and inspecting the current object.
type ConditionalStorage interface {
	PutIfAbsent(ctx context.Context, key string, body io.Reader) (versionID string, err error)
	Head(ctx context.Context, key string) (ObjectMetadata, error)
}

// ObjectMetadata describes the current object without reading its body.
type ObjectMetadata struct {
	VersionID string
	ETag      string
	Size      int64  // Bytes, or -1 if unknown.
	SHA256    string // Base64 full-object SHA-256, or empty if unavailable.
}

// PutIfAbsent writes only if there is no current object at key. It stores the
// full-object SHA-256 and returns the version ID from that write. An existing
// object returns core.ErrAlreadyExists. An unversioned write can return an
// empty ID or "null".
func (c *Client) PutIfAbsent(ctx context.Context, key string, body io.Reader) (string, error) {
	return c.put(ctx, key, body, true)
}

// Head returns metadata for the current object. Composite checksums are omitted.
func (c *Client) Head(ctx context.Context, key string) (ObjectMetadata, error) {
	if err := validateKey(key); err != nil {
		return ObjectMetadata{}, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "head object", key, func(ctx context.Context) (ObjectMetadata, error) {
		out, err := c.native.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key), ChecksumMode: types.ChecksumModeEnabled,
		})
		if err != nil {
			return ObjectMetadata{}, err
		}
		meta := ObjectMetadata{VersionID: aws.ToString(out.VersionId), ETag: aws.ToString(out.ETag), Size: -1}
		if out.ContentLength != nil {
			meta.Size = *out.ContentLength
		}
		if digest := aws.ToString(out.ChecksumSHA256); out.ChecksumType != types.ChecksumTypeComposite && validSHA256(digest) {
			meta.SHA256 = digest
		}
		return meta, nil
	})
}

func isPreconditionFailed(err error) bool {
	var code interface{ ErrorCode() string }
	var status interface{ HTTPStatusCode() int }
	return (errors.As(err, &code) && code.ErrorCode() == "PreconditionFailed") ||
		(errors.As(err, &status) && status.HTTPStatusCode() == http.StatusPreconditionFailed)
}
