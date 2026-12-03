// Package cachetest supplies a process-local cache store for tests.
package cachetest

import (
	"context"
	"sync"
	"time"
)

type entry[V any] struct {
	value V
	until time.Time
}

// Store keeps entries in memory and expires them on lookup.
type Store[V any] struct {
	mu      sync.Mutex
	entries map[string]entry[V]
}

// New returns an empty store.
func New[V any]() *Store[V] {
	return &Store[V]{entries: make(map[string]entry[V])}
}

// Get returns a live entry, if present.
func (s *Store[V]) Get(ctx context.Context, key string) (V, bool, error) {
	var zero V
	if err := ctx.Err(); err != nil {
		return zero, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.entries[key]
	if !ok || !time.Now().Before(item.until) {
		delete(s.entries, key)
		return zero, false, nil
	}
	return item.value, true, nil
}

// Put stores the value for the specified TTL.
func (s *Store[V]) Put(ctx context.Context, key string, value V, ttl time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = entry[V]{value, time.Now().Add(ttl)}
	return nil
}
