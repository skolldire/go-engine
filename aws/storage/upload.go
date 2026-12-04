package storage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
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

// UploadOptions selects optional headers to sign for a direct upload.
type UploadOptions struct{ ContentType string }

// ConfirmedUploadMetadata includes the stored Content-Type.
type ConfirmedUploadMetadata struct {
	ConfirmedUpload
	ContentType string `json:"content_type,omitempty"`
}

// VerifiedUploader signs and confirms direct uploads with metadata.
type VerifiedUploader interface {
	PresignUploadWithOptions(context.Context, string, UploadSpec, time.Duration, UploadOptions) (PresignedUpload, error)
	ConfirmUploadWithMetadata(context.Context, string, UploadSpec) (ConfirmedUploadMetadata, error)
}

type contentTypeSigner struct{ value string }

func (s contentTypeSigner) PresignHTTP(ctx context.Context, credentials aws.Credentials, req *http.Request, payload, service, region string, at time.Time, opts ...func(*v4.SignerOptions)) (string, http.Header, error) {
	// The SDK can strip Content-Type for an empty request before signing.
	req.Header.Set("Content-Type", s.value)
	return v4.NewSigner().PresignHTTP(ctx, credentials, req, payload, service, region, at, opts...)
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
	return c.PresignUploadWithOptions(ctx, key, spec, ttl, UploadOptions{})
}

// PresignUploadWithOptions optionally signs an exact Content-Type header.
func (c *Client) PresignUploadWithOptions(ctx context.Context, key string, spec UploadSpec, ttl time.Duration, opts UploadOptions) (PresignedUpload, error) {
	if opts.ContentType != "" {
		if _, _, err := mime.ParseMediaType(opts.ContentType); err != nil || strings.ContainsAny(opts.ContentType, "\r\n") || strings.TrimSpace(opts.ContentType) != opts.ContentType {
			return PresignedUpload{}, &ConfigError{Field: "ContentType", Reason: "requires a valid media type"}
		}
	}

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
		}, func(options *s3.PresignOptions) {
			options.Expires = ttl
			if opts.ContentType != "" {
				options.Presigner = contentTypeSigner{opts.ContentType}
			}
		})
		if err != nil {
			return PresignedUpload{}, err
		}
		headers := signed.SignedHeader.Clone()
		headers.Del("Host")
		headers.Del("Content-Length")
		if opts.ContentType != "" && headers.Get("Content-Type") != opts.ContentType {
			return PresignedUpload{}, errors.New("S3 presigner omitted the requested Content-Type")
		}
		return PresignedUpload{URL: signed.URL, Headers: headers}, nil
	})
}

// ConfirmUpload checks the size and stored full-object SHA-256 in one HEAD
// request. The caller supplies the expectations saved when authorizing the upload.
func (c *Client) ConfirmUpload(ctx context.Context, key string, spec UploadSpec) (ConfirmedUpload, error) {
	result, err := c.ConfirmUploadWithMetadata(ctx, key, spec)
	return result.ConfirmedUpload, err
}

// ConfirmUploadWithMetadata confirms the bytes and returns the stored media type.
func (c *Client) ConfirmUploadWithMetadata(ctx context.Context, key string, spec UploadSpec) (ConfirmedUploadMetadata, error) {
	if err := validateKey(key); err != nil {
		return ConfirmedUploadMetadata{}, err
	}
	if err := c.validateUpload(spec); err != nil {
		return ConfirmedUploadMetadata{}, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "confirm upload", key, func(ctx context.Context) (ConfirmedUploadMetadata, error) {
		result, err := c.native.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key), ChecksumMode: types.ChecksumModeEnabled,
		})
		if err != nil {
			return ConfirmedUploadMetadata{}, err
		}
		if result.ContentLength == nil {
			return ConfirmedUploadMetadata{}, errors.New("missing upload size")
		}
		if *result.ContentLength != spec.Size {
			return ConfirmedUploadMetadata{}, fmt.Errorf("%w: expected %d bytes, got %d", ErrUploadSizeMismatch, spec.Size, *result.ContentLength)
		}
		digest := aws.ToString(result.ChecksumSHA256)
		if result.ChecksumType == types.ChecksumTypeComposite || !validSHA256(digest) {
			return ConfirmedUploadMetadata{}, ErrUploadChecksumUnavailable
		}
		if digest != spec.SHA256 {
			return ConfirmedUploadMetadata{}, ErrUploadChecksumMismatch
		}
		return ConfirmedUploadMetadata{ConfirmedUpload: ConfirmedUpload{Key: key, UploadSpec: spec, ETag: aws.ToString(result.ETag), VersionID: aws.ToString(result.VersionId)}, ContentType: aws.ToString(result.ContentType)}, nil
	})
}
