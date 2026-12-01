package postgres

import (
	"database/sql"
	"errors"
	"testing"
)

func TestNew(t *testing.T) {
	c := DefaultConfig()
	if _, err := New(nil, c); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("unexpected nil pool error: %v", err)
	}
	d, err := New(new(sql.DB), c)
	if err != nil || d.Name() != "postgres" {
		t.Fatalf("unexpected constructor result: %v, %v", d, err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add(int64(0))
	f.Add(int64(-1))
	f.Fuzz(func(t *testing.T, n int64) {
		cfg := DefaultConfig()
		cfg.DisableReturning = n > 0
		if err := cfg.Validate(); err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
