// Package tabletest provides a typed in-memory table implementation.
package tabletest

import (
	"context"
	"encoding/json"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
)

// Store holds items encoded as JSON and derives keys with a caller function.
type Store[T any] struct {
	mu     sync.RWMutex
	values map[string][]byte
	key    func(T) table.Key
	tokens map[string]transactionToken
}

// New creates an empty fake table.
func New[T any](key func(T) table.Key) *Store[T] {
	return &Store[T]{values: make(map[string][]byte), key: key, tokens: make(map[string]transactionToken)}
}

func check(ctx context.Context) error {
	if ctx == nil {
		return core.ErrInvalidInput
	}
	return ctx.Err()
}

func encode(key table.Key) (string, error) {
	b, err := json.Marshal(key)
	return string(b), err
}

// Get returns the stored item or ErrNotFound.
func (s *Store[T]) Get(ctx context.Context, key table.Key) (T, error) {
	var value T
	if err := check(ctx); err != nil {
		return value, err
	}
	id, err := encode(key)
	if err != nil {
		return value, err
	}
	s.mu.RLock()
	b, ok := s.values[id]
	s.mu.RUnlock()
	if !ok {
		return value, core.ErrNotFound
	}
	err = json.Unmarshal(b, &value)
	return value, err
}

// Put stores a copy of the item.
func (s *Store[T]) Put(ctx context.Context, value T) error {
	return s.Transaction(ctx, table.Write[T]{Put: &value})
}

// Delete removes one item.
func (s *Store[T]) Delete(ctx context.Context, key table.Key) error {
	return s.Transaction(ctx, table.Write[T]{Delete: &key})
}

// Update sets attributes by their JSON field keys.
func (s *Store[T]) Update(ctx context.Context, key table.Key, patch map[string]any) error {
	if err := check(ctx); err != nil {
		return err
	}
	id, err := encode(key)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.values[id]
	if !ok {
		return core.ErrNotFound
	}
	var body map[string]json.RawMessage
	if err = json.Unmarshal(stored, &body); err != nil {
		return err
	}
	for k, v := range patch {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		body[k] = b
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	var value T
	if err = json.Unmarshal(b, &value); err != nil {
		return err
	}
	if !reflect.DeepEqual(key, s.key(value)) {
		return core.ErrInvalidInput
	}
	s.values[id] = b
	return nil
}

// Query iterates through a snapshot for the specified partition.
func (s *Store[T]) Query(ctx context.Context, pk any, opts table.QueryOptions) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		if err := check(ctx); err != nil {
			yield(zero, err)
			return
		}
		s.mu.RLock()
		items := maps.Clone(s.values)
		s.mu.RUnlock()
		ids := slices.Sorted(maps.Keys(items))
		if opts.Descending {
			slices.Reverse(ids)
		}
		for _, id := range ids {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			var value T
			if err := json.Unmarshal(items[id], &value); err != nil {
				yield(zero, err)
				return
			}
			key := s.key(value)
			if !reflect.DeepEqual(key.PK, pk) {
				continue
			}
			sk, _ := key.SK.(string)
			if strings.HasPrefix(sk, opts.SortPrefix) && !yield(value, nil) {
				return
			}
		}
	}
}

// Transaction publishes all prepared updates together.
func (s *Store[T]) Transaction(ctx context.Context, writes ...table.Write[T]) error {
	if err := check(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := maps.Clone(s.values)
	for _, operation := range writes {
		if (operation.Put == nil) == (operation.Delete == nil) {
			return core.ErrInvalidInput
		}
		if operation.Put != nil {
			id, err := encode(s.key(*operation.Put))
			if err != nil {
				return err
			}
			b, err := json.Marshal(*operation.Put)
			if err != nil {
				return err
			}
			next[id] = b
		} else {
			id, err := encode(*operation.Delete)
			if err != nil {
				return err
			}
			delete(next, id)
		}
	}
	s.values = next
	return nil
}
