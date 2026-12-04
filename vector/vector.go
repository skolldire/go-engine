// Package vector defines a small cosine-distance vector store port.
package vector

import (
	"context"
	"errors"
	"math"
	"unicode/utf8"
)

// ErrInvalidInput indicates that a write or query violates the portable limits.
var ErrInvalidInput = errors.New("vector: invalid input")

// Entry associates an embedding with a stable key and string metadata.
type Entry struct {
	Key      string
	Values   []float32
	Metadata map[string]string
}

// Query searches for nearest neighbors with exact metadata equality filters.
type Query struct {
	Values []float32
	Limit  int
	Equals map[string]string
}

// Hit contains the matching key, metadata and cosine distance. Lower is closer.
type Hit struct {
	Key      string
	Distance float64
	Metadata map[string]string
}

// Store supports upserts, exact-filter search and idempotent deletion.
type Store interface {
	Put(context.Context, Entry) error
	Query(context.Context, Query) ([]Hit, error)
	Delete(context.Context, string) error
}

// ValidateKey checks the portable UTF-8 key limit.
func ValidateKey(key string) error {
	if len(key) == 0 || len(key) > 1024 || !utf8.ValidString(key) {
		return ErrInvalidInput
	}
	return nil
}

// ValidateVector checks the configured dimension and rejects zero or nonfinite vectors.
func ValidateVector(values []float32, dimension int) error {
	if dimension < 1 || dimension > 4096 || len(values) != dimension {
		return ErrInvalidInput
	}
	nonzero := false
	for _, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return ErrInvalidInput
		}
		nonzero = nonzero || value != 0
	}
	if !nonzero {
		return ErrInvalidInput
	}
	return nil
}

// ValidateMetadata checks limits shared by search filters and stored metadata.
func ValidateMetadata(metadata map[string]string) error {
	if len(metadata) > 50 {
		return ErrInvalidInput
	}
	for k, v := range metadata {
		if k == "" || k[0] == '$' || len(k) > 256 || len(v) > 2048 || !utf8.ValidString(k) || !utf8.ValidString(v) {
			return ErrInvalidInput
		}
	}
	return nil
}

// Validate checks the query and fills in its default limit.
func (q Query) Validate(dimension int) (int, error) {
	limit := q.Limit
	if limit == 0 {
		limit = 10
	}
	if limit < 1 || limit > 100 {
		return 0, ErrInvalidInput
	}
	return limit, errors.Join(ValidateVector(q.Values, dimension), ValidateMetadata(q.Equals))
}
