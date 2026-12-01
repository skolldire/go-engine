// Package secretstest provides an in-memory secret lookup.
package secretstest

import (
	"context"
	"maps"

	"github.com/skolldire/go-engine/aws/core"
)

// Store implements the backing operations for the selected dialect.
type Store struct{ entries map[string]string }

// New constructs an instance with caller-supplied settings.
func New(entries map[string]string) *Store { return &Store{entries: maps.Clone(entries)} }

// Get retrieves the named entry.
func (s *Store) Get(ctx context.Context, name string) (string, error) {
	if ctx == nil || name == "" {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	value, ok := s.entries[name]
	if !ok {
		return "", core.ErrNotFound
	}
	return value, nil
}
