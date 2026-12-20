package vector

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrNamespaceMismatch indicates a backend returned data outside the requested namespace.
var ErrNamespaceMismatch = errors.New("vector: inconsistent namespace in search results")

const namespaceField = "go_engine_namespace"

type namespaceStore struct {
	store        Store
	name, prefix string
}

// WithNamespace scopes writes, searches and deletes to a caller-assigned,
// immutable namespace. Backends must support equality filtering and return
// metadata. Reserve the go_engine_namespace field and use a dedicated index.
func WithNamespace(store Store, name string) (Store, error) {
	if store == nil || strings.TrimSpace(name) == "" || len(name) > 1024 || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return nil, ErrInvalidInput
	}
	prefix := strconv.Itoa(len(name)) + ":" + name + ":"
	if len(prefix) >= 1024 {
		return nil, ErrInvalidInput
	}
	return &namespaceStore{store, name, prefix}, nil
}

func (s *namespaceStore) key(key string) (string, error) {
	if ValidateKey(key) != nil || len(s.prefix)+len(key) > 1024 {
		return "", ErrInvalidInput
	}
	return s.prefix + key, nil
}

func (s *namespaceStore) metadata(m map[string]string) (map[string]string, error) {
	if _, found := m[namespaceField]; found || len(m) >= 50 || ValidateMetadata(m) != nil {
		return nil, ErrInvalidInput
	}
	out := map[string]string{namespaceField: s.name}
	maps.Copy(out, m)
	return out, nil
}

func (s *namespaceStore) Put(ctx context.Context, e Entry) error {
	key, err := s.key(e.Key)
	if err != nil {
		return err
	}
	e.Key = key
	e.Metadata, err = s.metadata(e.Metadata)
	if err != nil {
		return err
	}
	return s.store.Put(ctx, e)
}

func (s *namespaceStore) Delete(ctx context.Context, key string) error {
	physical, err := s.key(key)
	if err != nil {
		return err
	}
	return s.store.Delete(ctx, physical)
}

func (s *namespaceStore) Query(ctx context.Context, q Query) ([]Hit, error) {
	filters, err := s.metadata(q.Equals)
	if err != nil {
		return nil, err
	}
	q.Equals = filters
	hits, err := s.store.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]Hit, 0, len(hits))
	for _, hit := range hits {
		logical, ok := strings.CutPrefix(hit.Key, s.prefix)
		if !ok || ValidateKey(logical) != nil || hit.Metadata[namespaceField] != s.name {
			return nil, ErrNamespaceMismatch
		}
		hit.Key = logical
		hit.Metadata = maps.Clone(hit.Metadata)
		delete(hit.Metadata, namespaceField)
		out = append(out, hit)
	}
	return out, nil
}
