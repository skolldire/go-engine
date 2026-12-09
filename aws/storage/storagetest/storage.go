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
	body                               []byte
	created                            time.Time
	version, contentType, etag, sha256 string
}

// Store implements storage.Storage in memory.
type Store struct {
	mu       sync.RWMutex
	objects  map[string]object
	versions map[string]map[string]object
	uploads  map[string]directUpload
	sequence uint64
}

// New returns an empty store.
func New() *Store {
	return &Store{objects: make(map[string]object), versions: make(map[string]map[string]object), uploads: make(map[string]directUpload)}
}

// Put stores a copy of the object.
func (s *Store) Put(ctx context.Context, key string, body io.Reader) error {
	_, err := s.PutWithVersion(ctx, key, body)
	return err
}

// PutWithVersion stores a copy of the object and returns its simulated version.
func (s *Store) PutWithVersion(ctx context.Context, key string, body io.Reader) (string, error) {
	return s.put(ctx, key, body, false)
}

// PutIfAbsent stores an object only if its key has no current entry.
func (s *Store) PutIfAbsent(ctx context.Context, key string, body io.Reader) (string, error) {
	return s.put(ctx, key, body, true)
}

func (s *Store) put(ctx context.Context, key string, body io.Reader, onlyIfAbsent bool) (string, error) {
	if ctx == nil || key == "" || body == nil {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	b, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.objects[key]; onlyIfAbsent && exists {
		return "", core.ErrAlreadyExists
	}
	return s.save(key, b, "", onlyIfAbsent), nil
}

// Head returns metadata for the current simulated object.
func (s *Store) Head(ctx context.Context, key string) (storage.ObjectMetadata, error) {
	item, err := s.find(ctx, key, "")
	if err != nil {
		return storage.ObjectMetadata{}, err
	}
	return storage.ObjectMetadata{
		VersionID: item.version, ETag: item.etag, Size: int64(len(item.body)),
		SHA256: item.sha256,
	}, nil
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

// PresignGetURL signs a temporary download URL.
func (s *Store) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return fakeURL(ctx, "get", key, ttl)
}

// PresignGetVersionURL returns a simulated URL for a distinct version.
func (s *Store) PresignGetVersionURL(ctx context.Context, key, versionID string, ttl time.Duration) (string, error) {
	if versionID == "" || versionID == "null" {
		return "", core.ErrInvalidInput
	}
	signed, err := fakeURL(ctx, "get", key, ttl)
	if err != nil {
		return "", err
	}
	return signed + "?versionId=" + url.QueryEscape(versionID), nil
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
	return s.OpenWithOptions(ctx, key, storage.OpenOptions{Range: span})
}

// OpenWithOptions returns an independent reader for the selected version and range.
func (s *Store) OpenWithOptions(ctx context.Context, key string, opts storage.OpenOptions) (*storage.Download, error) {
	span := opts.Range
	if span != nil && (span.Start < 0 || (span.End != nil && *span.End < span.Start)) {
		return nil, core.ErrInvalidInput
	}
	item, err := s.find(ctx, key, opts.VersionID)
	if err != nil {
		return nil, err
	}
	if opts.IfMatch != "" && opts.IfMatch != item.etag {
		return nil, storage.ErrObjectChanged
	}
	body := item.body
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

var _ storage.VersionedStorage = (*Store)(nil)

var _ storage.Streamer = (*Store)(nil)

var _ storage.ConditionalStorage = (*Store)(nil)
