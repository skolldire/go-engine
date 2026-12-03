// Package secretsmanagertest provides a deterministic read-only secret store.
package secretsmanagertest

import (
	"context"
	"maps"

	"github.com/skolldire/go-engine/aws/core"
)

// Store returns values from a snapshot of the supplied secrets.
type Store struct{ values map[string]string }

// New copies the supplied secrets.
func New(values map[string]string) Store { return Store{values: maps.Clone(values)} }

// Get returns the named secret or core.ErrNotFound.
func (s Store) Get(ctx context.Context, name string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	value, ok := s.values[name]
	if !ok {
		return "", core.ErrNotFound
	}
	return value, nil
}
