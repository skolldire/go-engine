// Package storage stores Go values and byte streams in a configured bucket.
package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/skolldire/go-engine/aws/core"
)

const maxObjectBytes = 64 << 20

// Config selects a bucket and bounds buffered objects and verified uploads.
type Config struct {
	Bucket         string `json:"bucket" mapstructure:"bucket"`
	MaxObjectBytes int64  `json:"max_object_bytes" mapstructure:"max_object_bytes"`
}

// ConfigError describes rejected input.
type ConfigError = core.ConfigError

// DefaultConfig returns a 16 MiB object limit.
func DefaultConfig() Config { return Config{MaxObjectBytes: 16 << 20} }

// Validate checks the bucket name and object limit. Zero selects the default limit.
func (c Config) Validate() error {
	if len(c.Bucket) < 3 || len(c.Bucket) > 63 || strings.Trim(c.Bucket, ".-") != c.Bucket ||
		strings.ContainsFunc(c.Bucket, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '.' && r != '-' }) {
		return &ConfigError{Field: "Bucket", Reason: "must be a lowercase bucket name"}
	}
	if c.MaxObjectBytes < 0 || c.MaxObjectBytes > maxObjectBytes {
		return &ConfigError{Field: "MaxObjectBytes", Reason: "must be between 0 and 64 MiB"}
	}
	return nil
}

// Object is a listing entry.
type Object struct {
	Key      string
	Size     int64
	Modified time.Time
}

// Storage is the application object storage port.
type Storage interface {
	Put(context.Context, string, io.Reader) error
	Get(context.Context, string) ([]byte, error)
	Delete(context.Context, string) error
	Exists(context.Context, string) (bool, error)
	List(context.Context, string) iter.Seq2[Object, error]
	PresignGetURL(context.Context, string, time.Duration) (string, error)
	PresignPutURL(context.Context, string, time.Duration) (string, error)
}

// VersionedStorage writes objects and signs downloads for a specific version.
type VersionedStorage interface {
	PutWithVersion(context.Context, string, io.Reader) (string, error)
	PresignGetVersionURL(context.Context, string, string, time.Duration) (string, error)
}

// Dependencies contains optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client implements Storage for a single bucket.
type Client struct {
	session *core.Session
	native  *s3.Client
	presign *s3.PresignClient
	cfg     Config
	deps    Dependencies
}

// New constructs a bucket client without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxObjectBytes == 0 {
		cfg.MaxObjectBytes = DefaultConfig().MaxObjectBytes
	}
	sdk := s3.NewFromConfig(session.Raw(), func(o *s3.Options) { o.UsePathStyle = session.Endpoint() != "" })
	return &Client{session: session, native: sdk, presign: s3.NewPresignClient(sdk), cfg: cfg, deps: deps}, nil
}

// Raw returns the native client.
func (c *Client) Raw() *s3.Client { return c.native }

func validateKey(key string) error {
	if key == "" || len(key) > 1024 {
		return &ConfigError{Field: "Key", Reason: "must contain between 1 and 1024 bytes"}
	}
	return nil
}

func readBounded(r io.Reader, maxBytes int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if int64(len(b)) > maxBytes {
		return nil, &ConfigError{Field: "Body", Reason: "object exceeds byte limit"}
	}
	return b, err
}

// Put reads a bounded object before uploading it.
func (c *Client) Put(ctx context.Context, key string, body io.Reader) error {
	_, err := c.PutWithVersion(ctx, key, body)
	return err
}

// PutWithVersion uploads an object and returns the version ID from that write.
// An empty ID or "null" means the write did not create a distinct version.
func (c *Client) PutWithVersion(ctx context.Context, key string, body io.Reader) (string, error) {
	return c.put(ctx, key, body, false)
}

func (c *Client) put(ctx context.Context, key string, body io.Reader, onlyIfAbsent bool) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}
	if body == nil {
		return "", &ConfigError{Field: "Body", Reason: "is required"}
	}
	b, err := readBounded(body, c.cfg.MaxObjectBytes)
	if err != nil {
		return "", err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "put object", key, func(ctx context.Context) (string, error) {
		input := &s3.PutObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key), Body: bytes.NewReader(b)}
		if onlyIfAbsent {
			input.IfNoneMatch = aws.String("*")
			digest := sha256.Sum256(b)
			input.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(digest[:]))
		}
		out, err := c.native.PutObject(ctx, input)
		if onlyIfAbsent && isPreconditionFailed(err) {
			return "", errors.Join(core.ErrAlreadyExists, err)
		}
		if err != nil {
			return "", err
		}
		return aws.ToString(out.VersionId), nil
	})
}

// Get downloads up to the configured byte limit.
func (c *Client) Get(ctx context.Context, key string) ([]byte, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "get object", key, func(ctx context.Context) ([]byte, error) {
		o, err := c.native.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key)})
		if err != nil {
			return nil, err
		}
		b, readErr := readBounded(o.Body, c.cfg.MaxObjectBytes)
		return b, errors.Join(readErr, o.Body.Close())
	})
}

// Delete removes an object.
func (c *Client) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	_, err := core.Call(ctx, c.session, c.deps.Wrap, "delete object", key, func(ctx context.Context) (*s3.DeleteObjectOutput, error) {
		return c.native.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key)})
	})
	return err
}

// Exists checks for an object. A missing object returns false and nil.
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	if err := validateKey(key); err != nil {
		return false, err
	}
	_, err := core.CallRead(ctx, c.session, c.deps.Wrap, "check object", key, func(ctx context.Context) (*s3.HeadObjectOutput, error) {
		return c.native.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key)})
	})
	if errors.Is(err, core.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// List lazily pages through objects with the given prefix.
func (c *Client) List(ctx context.Context, prefix string) iter.Seq2[Object, error] {
	return func(yield func(Object, error) bool) {
		var token *string
		for {
			page, err := core.CallRead(ctx, c.session, c.deps.Wrap, "list objects", c.cfg.Bucket, func(ctx context.Context) (*s3.ListObjectsV2Output, error) {
				return c.native.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(c.cfg.Bucket), Prefix: aws.String(prefix), ContinuationToken: token})
			})
			if err != nil {
				yield(Object{}, err)
				return
			}
			for _, o := range page.Contents {
				if !yield(Object{aws.ToString(o.Key), aws.ToInt64(o.Size), aws.ToTime(o.LastModified)}, nil) {
					return
				}
			}
			if page.NextContinuationToken == nil || aws.ToString(token) == aws.ToString(page.NextContinuationToken) {
				return
			}
			token = page.NextContinuationToken
		}
	}
}

func validateSign(key string, ttl time.Duration) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if ttl <= 0 || ttl > 7*24*time.Hour {
		return &ConfigError{Field: "TTL", Reason: "must be positive and at most seven days"}
	}
	return nil
}

// PresignGetURL signs a temporary download URL.
func (c *Client) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return c.presignGetURL(ctx, key, nil, ttl)
}

// PresignGetVersionURL signs a temporary download URL for a distinct version.
func (c *Client) PresignGetVersionURL(ctx context.Context, key, versionID string, ttl time.Duration) (string, error) {
	if versionID == "" || versionID == "null" {
		return "", &ConfigError{Field: "VersionID", Reason: "must identify a distinct object version"}
	}
	return c.presignGetURL(ctx, key, &versionID, ttl)
}

func (c *Client) presignGetURL(ctx context.Context, key string, versionID *string, ttl time.Duration) (string, error) {
	if err := validateSign(key, ttl); err != nil {
		return "", err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "sign download", key, func(ctx context.Context) (string, error) {
		out, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key), VersionId: versionID}, func(o *s3.PresignOptions) { o.Expires = ttl })
		if err != nil {
			return "", err
		}
		return out.URL, nil
	})
}

// PresignPutURL signs a temporary upload URL.
func (c *Client) PresignPutURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if err := validateSign(key, ttl); err != nil {
		return "", err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "sign upload", key, func(ctx context.Context) (string, error) {
		out, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(c.cfg.Bucket), Key: aws.String(key)}, func(o *s3.PresignOptions) { o.Expires = ttl })
		if err != nil {
			return "", err
		}
		return out.URL, nil
	})
}

// PutJSON serializes a value and stores it through the port.
func PutJSON[T any](ctx context.Context, port Storage, key string, value T) error {
	body, err := json.Marshal(value)
	if err != nil {
		return errors.Join(core.ErrInvalidInput, err)
	}
	return port.Put(ctx, key, bytes.NewReader(body))
}

// GetJSON reads and decodes an object through the port.
func GetJSON[T any](ctx context.Context, port Storage, key string) (T, error) {
	var value T
	b, err := port.Get(ctx, key)
	if err != nil {
		return value, err
	}
	if err = json.Unmarshal(b, &value); err != nil {
		return value, errors.Join(core.ErrInvalidInput, err)
	}
	return value, nil
}
