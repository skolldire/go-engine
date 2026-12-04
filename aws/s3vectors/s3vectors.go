// Package s3vectors stores and queries typed vector metadata in Amazon S3 Vectors.
package s3vectors

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/s3vectors"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors/document"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors/types"
	smithydocument "github.com/aws/smithy-go/document"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects an existing vector bucket and index by name.
type Config struct {
	Bucket    string `mapstructure:"bucket"`
	Index     string `mapstructure:"index"`
	Dimension int    `mapstructure:"dimension"`
}

// ConfigError describes invalid client settings or operation input.
type ConfigError = core.ConfigError

// DefaultConfig leaves the index and its dimension for the caller to select.
func DefaultConfig() Config { return Config{} }

var resourceName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

// Validate checks the configured names and dimension.
func (c Config) Validate() error {
	if !resourceName.MatchString(c.Bucket) {
		return &ConfigError{Field: "bucket", Reason: "must be a vector bucket name of 3 to 63 characters"}
	}
	if !resourceName.MatchString(c.Index) {
		return &ConfigError{Field: "index", Reason: "must be an index name of 3 to 63 characters"}
	}
	if c.Dimension < 1 || c.Dimension > 4096 {
		return &ConfigError{Field: "dimension", Reason: "must be between 1 and 4096"}
	}
	return nil
}

// Dependencies supplies an optional operation decorator.
type Dependencies struct{ Wrap core.Middleware }

// Client operates on one index and a fixed metadata type.
type Client[M any] struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New builds a client without contacting AWS.
func New[M any](session *core.Session, cfg Config, deps Dependencies) (*Client[M], error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client[M]{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, deps: deps}, nil
}

// Dimension returns the configured index dimension.
func (c *Client[M]) Dimension() int { return c.cfg.Dimension }

// Raw exposes the SDK client for administrative operations.
func (c *Client[M]) Raw() *sdk.Client { return c.native }

// Vector is an embedding and its application-defined JSON metadata.
type Vector[M any] struct {
	Key      string
	Values   []float32
	Metadata M
}

// Query requests nearest neighbors with optional exact-match string filters.
type Query struct {
	Values []float32
	TopK   int
	Equals map[string]string
}

// Hit is a matching vector key, distance and decoded metadata.
type Hit[M any] struct {
	Key      string  `json:"key"`
	Distance float32 `json:"distance"`
	Metadata M       `json:"metadata"`
}

func finite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

func (c *Client[M]) vector(values []float32) (types.VectorData, error) {
	if len(values) != c.cfg.Dimension {
		return nil, &ConfigError{Field: "values", Reason: "length must match the index dimension"}
	}
	for _, value := range values {
		if !finite(value) {
			return nil, &ConfigError{Field: "values", Reason: "must contain finite numbers"}
		}
	}
	return &types.VectorDataMemberFloat32{Value: values}, nil
}

func validateVectorKey(key string) error {
	if key == "" || len(key) > 1024 || !utf8.ValidString(key) {
		return &ConfigError{Field: "key", Reason: "must contain 1 to 1024 bytes of valid UTF-8"}
	}
	return nil
}

// Put inserts or replaces a vector by key.
func (c *Client[M]) Put(ctx context.Context, vector Vector[M]) error {
	if err := validateVectorKey(vector.Key); err != nil {
		return err
	}
	values, err := c.vector(vector.Values)
	if err != nil {
		return err
	}
	metadata, err := encodeMetadata(vector.Metadata)
	if err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.deps.Wrap, "put vector", c.cfg.Index, func(ctx context.Context) (*sdk.PutVectorsOutput, error) {
		return c.native.PutVectors(ctx, &sdk.PutVectorsInput{
			VectorBucketName: aws.String(c.cfg.Bucket), IndexName: aws.String(c.cfg.Index),
			Vectors: []types.PutInputVector{{Key: aws.String(vector.Key), Data: values, Metadata: metadata}},
		})
	})
	return err
}

// GetMetadata reads a vector's metadata by key or returns core.ErrNotFound.
func (c *Client[M]) GetMetadata(ctx context.Context, key string) (M, error) {
	var zero M
	if err := validateVectorKey(key); err != nil {
		return zero, err
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "get vector metadata", c.cfg.Index, func(ctx context.Context) (M, error) {
		out, err := c.native.GetVectors(ctx, &sdk.GetVectorsInput{
			VectorBucketName: aws.String(c.cfg.Bucket), IndexName: aws.String(c.cfg.Index),
			Keys: []string{key}, ReturnMetadata: true,
		})
		if err != nil {
			return zero, err
		}
		for _, item := range out.Vectors {
			if aws.ToString(item.Key) == key {
				return decodeMetadata[M](item.Metadata)
			}
		}
		return zero, core.ErrNotFound
	})
}

func decodeMetadata[M any](data document.Interface) (M, error) {
	var metadata M
	if data == nil {
		return metadata, nil
	}
	raw, err := data.MarshalSmithyDocument()
	if err != nil {
		return metadata, fmt.Errorf("read vector metadata: %w", err)
	}
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return metadata, fmt.Errorf("decode vector metadata: %w", err)
	}
	return metadata, nil
}

func encodeMetadata(value any) (document.Interface, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode vector metadata: %w: %w", core.ErrInvalidInput, err)
	}
	if bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	if raw[0] != '{' || len(raw) > 100*1024 {
		return nil, &ConfigError{Field: "metadata", Reason: "must be a JSON object of at most 100 KiB"}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var fields map[string]any
	if err := decoder.Decode(&fields); err != nil {
		return nil, fmt.Errorf("decode vector metadata: %w: %w", core.ErrInvalidInput, err)
	}
	if len(fields) > 50 {
		return nil, &ConfigError{Field: "metadata", Reason: "must contain at most 50 fields"}
	}
	return document.NewLazyDocument(smithyValue(fields)), nil
}

func smithyValue(value any) any {
	switch v := value.(type) {
	case json.Number:
		return smithydocument.Number(v)
	case map[string]any:
		for key, elem := range v {
			v[key] = smithyValue(elem)
		}
	case []any:
		for i, elem := range v {
			v[i] = smithyValue(elem)
		}
	}
	return value
}

// Query returns up to 100 nearest neighbors in service order. Zero TopK defaults to 10.
func (c *Client[M]) Query(ctx context.Context, query Query) ([]Hit[M], error) {
	values, err := c.vector(query.Values)
	if err != nil {
		return nil, err
	}
	if query.TopK == 0 {
		query.TopK = 10
	}
	if query.TopK < 1 || query.TopK > 100 {
		return nil, &ConfigError{Field: "top_k", Reason: "must be between 1 and 100"}
	}
	if len(query.Equals) > 50 {
		return nil, &ConfigError{Field: "equals", Reason: "must contain at most 50 filters"}
	}
	filters := make(map[string]map[string]string, len(query.Equals))
	for field, value := range query.Equals {
		if field == "" || field[0] == '$' || len(value) > 2048 {
			return nil, &ConfigError{Field: "equals", Reason: "requires a metadata field and a value of at most 2 KiB"}
		}
		filters[field] = map[string]string{"$eq": value}
	}
	input := &sdk.QueryVectorsInput{
		VectorBucketName: aws.String(c.cfg.Bucket), IndexName: aws.String(c.cfg.Index),
		QueryVector: values, TopK: aws.Int32(int32(query.TopK)), ReturnDistance: true, ReturnMetadata: true,
	}
	if len(filters) > 0 {
		input.Filter = document.NewLazyDocument(filters)
	}
	return core.CallRead(ctx, c.session, c.deps.Wrap, "query vectors", c.cfg.Index, func(ctx context.Context) ([]Hit[M], error) {
		return c.hits(ctx, *input, query.TopK)
	})
}

func (c *Client[M]) hits(ctx context.Context, input sdk.QueryVectorsInput, limit int) ([]Hit[M], error) {
	hits := make([]Hit[M], 0, limit)
	seen := make(map[string]bool)
	for len(hits) < limit {
		page, err := c.native.QueryVectors(ctx, &input)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Vectors {
			key := aws.ToString(item.Key)
			if key == "" || item.Distance == nil || !finite(*item.Distance) {
				return nil, errors.New("S3 Vectors hit is missing its key or distance")
			}
			metadata, err := decodeMetadata[M](item.Metadata)
			if err != nil {
				return nil, err
			}
			hits = append(hits, Hit[M]{Key: key, Distance: *item.Distance, Metadata: metadata})
			if len(hits) == limit {
				return hits, nil
			}
		}
		token := aws.ToString(page.NextToken)
		if token == "" {
			break
		}
		if seen[token] {
			return nil, errors.New("S3 Vectors repeated a pagination token")
		}
		seen[token] = true
		input.NextToken = page.NextToken
	}
	return hits, nil
}

// Delete removes the supplied vector if present.
func (c *Client[M]) Delete(ctx context.Context, key string) error {
	if err := validateVectorKey(key); err != nil {
		return err
	}
	_, err := core.Call(ctx, c.session, c.deps.Wrap, "delete vector", c.cfg.Index, func(ctx context.Context) (*sdk.DeleteVectorsOutput, error) {
		return c.native.DeleteVectors(ctx, &sdk.DeleteVectorsInput{VectorBucketName: aws.String(c.cfg.Bucket), IndexName: aws.String(c.cfg.Index), Keys: []string{key}})
	})
	return err
}
