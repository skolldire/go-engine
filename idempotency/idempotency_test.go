package idempotency

import (
	"errors"
	"testing"
	"time"
)

func TestConfigRequiresBudgets(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatal(err)
	}
	cfg.Retention, cfg.MaxResponseBytes = time.Minute, 1024
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func FuzzRequest(f *testing.F) {
	f.Add("orders", "key", "v1:123")
	f.Fuzz(func(t *testing.T, scope, key, fingerprint string) {
		err := (Request{Scope: scope, Key: key, Fingerprint: fingerprint}).Validate()
		wantErr := scope == "" || key == "" || fingerprint == "" || len(scope) > 256 || len(key) > 256 || len(fingerprint) > 256
		if errors.Is(err, ErrInvalidRequest) != wantErr {
			t.Fatalf("validation: %v", err)
		}
	})
}
