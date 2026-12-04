// Package vectors3 adapts an S3 Vectors cosine index to vector.Store.
package vectors3

import (
	"context"
	"errors"

	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/vector"
)

// Client wraps an existing cosine-distance index.
type Client struct {
	index *s3vectors.Client[map[string]string]
}

// NewCosine adapts an index provisioned with the cosine distance metric.
func NewCosine(index *s3vectors.Client[map[string]string]) (*Client, error) {
	if index == nil {
		return nil, vector.ErrInvalidInput
	}
	return &Client{index: index}, nil
}

var _ vector.Store = (*Client)(nil)

// Put inserts or updates a vector.
func (c *Client) Put(ctx context.Context, e vector.Entry) error {
	if err := errors.Join(vector.ValidateKey(e.Key), vector.ValidateVector(e.Values, c.index.Dimension()), vector.ValidateMetadata(e.Metadata)); err != nil {
		return err
	}
	return c.index.Put(ctx, s3vectors.Vector[map[string]string]{Key: e.Key, Values: e.Values, Metadata: e.Metadata})
}

// Query returns nearest neighbors in ascending cosine distance.
func (c *Client) Query(ctx context.Context, q vector.Query) ([]vector.Hit, error) {
	limit, err := q.Validate(c.index.Dimension())
	if err != nil {
		return nil, err
	}
	hits, err := c.index.Query(ctx, s3vectors.Query{Values: q.Values, TopK: limit, Equals: q.Equals})
	if err != nil {
		return nil, err
	}
	out := make([]vector.Hit, len(hits))
	for i, hit := range hits {
		out[i] = vector.Hit{Key: hit.Key, Distance: float64(hit.Distance), Metadata: hit.Metadata}
	}
	return out, nil
}

// Delete removes a vector by key.
func (c *Client) Delete(ctx context.Context, key string) error { return c.index.Delete(ctx, key) }
