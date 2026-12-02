// Package storagetest provides in-memory object storage.
package storagetest

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
)

type object struct {
	body    []byte
	created time.Time
}

// Store implements storage.Storage in memory.
type Store struct {
	mu      sync.RWMutex
	objects map[string]object
}

// New returns an empty store.
func New() *Store { return &Store{objects: make(map[string]object)} }

// Put stores a copy of the object.
func (s *Store) Put(ctx context.Context, key string, body io.Reader) error {
	if ctx == nil || key == "" || body == nil {
		return core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = object{b, time.Now()}
	return nil
}

// Get retrieves the named entry.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	if ctx == nil || key == "" {
		return nil, core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.objects[key]
	if !ok {
		return nil, core.ErrNotFound
	}
	return bytes.Clone(item.body), nil
}

// Delete removes the named entry.
func (s *Store) Delete(ctx context.Context, key string) error {
	if ctx == nil || key == "" {
		return core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

// Exists checks for the named entry.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	if ctx == nil || key == "" {
		return false, core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.objects[key]
	return ok, nil
}

// List iterates through matching objects.
func (s *Store) List(ctx context.Context, prefix string) iter.Seq2[storage.Object, error] {
	return func(yield func(storage.Object, error) bool) {
		if ctx == nil {
			yield(storage.Object{}, core.ErrInvalidInput)
			return
		}
		s.mu.RLock()
		snapshot := maps.Clone(s.objects)
		s.mu.RUnlock()
		for _, key := range slices.Sorted(maps.Keys(snapshot)) {
			if err := ctx.Err(); err != nil {
				yield(storage.Object{}, err)
				return
			}
			if strings.HasPrefix(key, prefix) {
				v := snapshot[key]
				if !yield(storage.Object{Key: key, Size: int64(len(v.body)), Modified: v.created}, nil) {
					return
				}
			}
		}
	}
}

// URLDescarga signs a temporary download URL.
//
// Deprecated: use PresignGetURL.
func (s *Store) URLDescarga(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return s.PresignGetURL(ctx, key, ttl)
}

// PresignGetURL signs a temporary download URL.
func (s *Store) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return fakeURL(ctx, "get", key, ttl)
}

// URLSubida signs a temporary upload URL.
//
// Deprecated: use PresignPutURL.
func (s *Store) URLSubida(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return s.PresignPutURL(ctx, key, ttl)
}

// PresignPutURL signs a temporary upload URL.
func (s *Store) PresignPutURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return fakeURL(ctx, "put", key, ttl)
}

func fakeURL(ctx context.Context, operation, key string, ttl time.Duration) (string, error) {
	if ctx == nil || key == "" || ttl <= 0 {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "https://storage.example.test/" + operation + "/" + url.PathEscape(key), nil
}

// Open returns an independent reader for the requested bytes.
func (s *Store) Open(ctx context.Context, key string, span *storage.ByteRange) (*storage.Download, error) {
	if span != nil && (span.Start < 0 || (span.End != nil && *span.End < span.Start)) {
		return nil, core.ErrInvalidInput
	}
	body, err := s.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	download := &storage.Download{Size: int64(len(body))}
	if span != nil {
		if span.Start >= download.Size {
			return nil, storage.ErrRangeNotSatisfiable
		}
		end := download.Size - 1
		if span.End != nil {
			end = min(end, *span.End)
		}
		download.ContentRange = fmt.Sprintf("bytes %d-%d/%d", span.Start, end, download.Size)
		body = body[span.Start : end+1]
		download.Size = int64(len(body))
	}
	download.Body = io.NopCloser(bytes.NewReader(body))
	return download, nil
}

var _ storage.Streamer = (*Store)(nil)
