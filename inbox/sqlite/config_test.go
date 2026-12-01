package sqlite

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/inbox"
)

func TestDefaults(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil, DefaultConfig()); !errors.Is(err, inbox.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("inbox")
	f.Add("invalid table")
	f.Fuzz(func(t *testing.T, table string) {
		cfg := DefaultConfig()
		cfg.Table = table
		if err := cfg.Validate(); err != nil && !errors.Is(err, inbox.ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
