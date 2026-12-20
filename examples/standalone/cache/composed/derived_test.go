package main

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skolldire/go-engine/cache"
	"github.com/skolldire/go-engine/cache/cachetest"
)

// Use opaque IDs from trusted state. The source revision must advance on
// deletion too. Reauthorize before serving an in-flight result.
func TestDerivedScope(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := cachetest.New[int]()
		c, err := cache.New(cache.DefaultConfig(), cache.Dependencies[int]{Store: store})
		if err != nil {
			t.Fatal(err)
		}
		// Tenant, user, permission epoch, model, prompt, schema, source generation, query ID.
		scope := [8]string{"t", "u", "v1", "m", "p", "s", "g1", "q"}
		loads := 0
		read := func(key [8]string) int {
			t.Helper()
			data, err := json.Marshal(key)
			if err != nil {
				t.Fatal(err)
			}
			v, err := c.GetOrLoad(t.Context(), string(data), func(context.Context) (int, error) { loads++; return loads, nil })
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		first := read(scope)
		if first != 1 || read(scope) != first {
			t.Fatal("missing cache hit")
		}
		for i := range scope {
			next := scope
			next[i] += "-new"
			if read(next) != i+2 {
				t.Fatal("cross-scope hit", i)
			}
		}
		// A late fill of the previous generation cannot populate its replacement.
		time.Sleep(cache.DefaultConfig().TTL + time.Second)
		next := scope
		next[6] = "g2"
		if read(scope) != 10 || read(next) != 11 {
			t.Fatal("expired or obsolete value reused")
		}
	})
}
