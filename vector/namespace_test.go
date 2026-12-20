package vector

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type index map[string]Entry

func (m index) Put(_ context.Context, e Entry) error     { m[e.Key] = e; return nil }
func (m index) Delete(_ context.Context, k string) error { delete(m, k); return nil }
func (m index) Query(_ context.Context, q Query) ([]Hit, error) {
	var hits []Hit
	for k, e := range m {
		if e.Metadata[namespaceField] == q.Equals[namespaceField] {
			hits = append(hits, Hit{Key: k, Metadata: e.Metadata})
		}
	}
	return hits, nil
}
func TestNamespaces(t *testing.T) {
	ctx := t.Context()
	backend := index{}
	a, err := WithNamespace(backend, "A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := WithNamespace(backend, "A:other")
	if err != nil {
		t.Fatal(err)
	}
	meta := map[string]string{"source": "one"}
	e := Entry{"same", []float32{1, 0}, meta}
	for _, store := range []Store{a, b} {
		if err := store.Put(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if len(meta) != 1 || len(backend) != 2 {
		t.Fatal("collision or caller metadata mutation")
	}
	q := Query{Values: e.Values, Equals: meta}
	for _, store := range []Store{a, b} {
		hits, err := store.Query(ctx, q)
		if err != nil || len(hits) != 1 || hits[0].Key != "same" || len(hits[0].Metadata) != 1 || len(meta) != 1 {
			t.Fatal(hits, err)
		}
	}
	if err := a.Delete(ctx, e.Key); err != nil {
		t.Fatal(err)
	}
	if hits, err := b.Query(ctx, q); err != nil || len(hits) != 1 {
		t.Fatal(hits, err)
	}
	if err := b.Delete(ctx, strings.Repeat("x", 1024)); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	for _, row := range backend {
		row.Metadata[namespaceField] = "A"
	}
	if hits, err := a.Query(ctx, q); !errors.Is(err, ErrNamespaceMismatch) || len(hits) != 0 {
		t.Fatal(hits, err)
	}
	q.Equals = map[string]string{namespaceField: "A"}
	if _, err := a.Query(ctx, q); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
}
func FuzzNamespace(f *testing.F) {
	f.Add("a:b", "c")
	f.Fuzz(func(t *testing.T, name, key string) {
		m := index{}
		s, err := WithNamespace(m, name)
		if err != nil {
			return
		}
		if err := s.Put(t.Context(), Entry{Key: key}); err != nil {
			return
		}
		hits, err := s.Query(t.Context(), Query{})
		if err != nil || len(hits) != 1 || hits[0].Key != key {
			t.Fatal("round trip failed")
		}
	})
}
