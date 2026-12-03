package storage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/skolldire/go-engine/aws/core"
)

var (
	// ErrUploadSizeMismatch indicates that the stored object has a different size.
	ErrUploadSizeMismatch = errors.New("upload size mismatch")
	// ErrUploadChecksumMismatch indicates that the stored object has a different SHA-256.
	ErrUploadChecksumMismatch = errors.New("upload SHA-256 mismatch")
	// ErrUploadChecksumUnavailable indicates that S3 did not report a full-object SHA-256.
	ErrUploadChecksumUnavailable = errors.New("full-object upload SHA-256 unavailable")
)

// UploadSpec describes the expected bytes. SHA256 is the padded standard Base64
// encoding of the raw 32-byte SHA-256 digest.
type UploadSpec struct {
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// PresignedUpload contains a PUT URL and the headers the uploader must set.
// The HTTP client supplies Host and Content-Length from the URL and body.
type PresignedUpload struct {
	URL     string      `json:"url"`
	Headers http.Header `json:"headers"`
}

// ConfirmedUpload describes the object snapshot that passed confirmation.
type ConfirmedUpload struct {
	Key string `json:"key"`
	UploadSpec
	ETag      string `json:"etag,omitempty"`
	VersionID string `json:"version_id,omitempty"`
}

func validSHA256(digest string) bool {
	if len(digest) != base64.StdEncoding.EncodedLen(sha256.Size) {
		return false
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(digest)
	return err == nil && len(decoded) == sha256.Size && base64.StdEncoding.EncodeToString(decoded) == digest
}

func (c *Client) validateUpload(spec UploadSpec) error {
	if spec.Size < 0 || spec.Size > c.cfg.MaxObjectBytes {
		return &ConfigError{Field: "Size", Reason: "must be nonnegative and within MaxObjectBytes"}
	}
	if !validSHA256(spec.SHA256) {
		return &ConfigError{Field: "SHA256", Reason: "must be a padded Base64 SHA-256 digest"}
	}
	return nil
}

// PresignUpload signs a direct PUT with SHA-256 and the size for nonempty
// objects. The uploader sends the returned headers and bytes directly to S3.
func (c *Client) PresignUpload(ctx context.Context, key string, spec UploadSpec, ttl time.Duration) (PresignedUpload, error) {
	if err := validateSign(key, ttl); err != nil {
		return PresignedUpload{}, err
	}
	if err := c.validateUpload(spec); err != nil {
		return PresignedUpload{}, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "sign verified upload", key, func(ctx context.Context) (PresignedUpload, error) {
		signed, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key),
			ContentLength: aws.Int64(spec.Size), ChecksumSHA256: aws.String(spec.SHA256),
		}, func(options *s3.PresignOptions) { options.Expires = ttl })
		if err != nil {
			return PresignedUpload{}, err
		}
		headers := signed.SignedHeader.Clone()
		headers.Del("Host")
		headers.Del("Content-Length")
		return PresignedUpload{URL: signed.URL, Headers: headers}, nil
	})
}

// ConfirmUpload checks the size and stored full-object SHA-256 in one HEAD
// request. The caller supplies the expectations saved when authorizing the upload.
func (c *Client) ConfirmUpload(ctx context.Context, key string, spec UploadSpec) (ConfirmedUpload, error) {
	if err := validateKey(key); err != nil {
		return ConfirmedUpload{}, err
	}
	if err := c.validateUpload(spec); err != nil {
		return ConfirmedUpload{}, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "confirm upload", key, func(ctx context.Context) (ConfirmedUpload, error) {
		result, err := c.native.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key), ChecksumMode: types.ChecksumModeEnabled,
		})
		if err != nil {
			return ConfirmedUpload{}, err
		}
		if result.ContentLength == nil {
			return ConfirmedUpload{}, errors.New("missing upload size")
		}
		if *result.ContentLength != spec.Size {
			return ConfirmedUpload{}, fmt.Errorf("%w: expected %d bytes, got %d", ErrUploadSizeMismatch, spec.Size, *result.ContentLength)
		}
		digest := aws.ToString(result.ChecksumSHA256)
		if result.ChecksumType == types.ChecksumTypeComposite || !validSHA256(digest) {
			return ConfirmedUpload{}, ErrUploadChecksumUnavailable
		}
		if digest != spec.SHA256 {
			return ConfirmedUpload{}, ErrUploadChecksumMismatch
		}
		return ConfirmedUpload{Key: key, UploadSpec: spec, ETag: aws.ToString(result.ETag), VersionID: aws.ToString(result.VersionId)}, nil
	})
}
