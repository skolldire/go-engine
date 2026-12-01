package sqlite

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/idempotency"
)

func TestDefaults(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil, DefaultConfig()); !errors.Is(err, idempotency.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("idempotency_keys")
	f.Add("invalid table")
	f.Fuzz(func(t *testing.T, name string) {
		cfg := DefaultConfig()
		cfg.Table = name
		if err := cfg.Validate(); err != nil && !errors.Is(err, idempotency.ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
