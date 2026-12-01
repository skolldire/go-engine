package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/skolldire/go-engine/idempotency"
)

func FuzzTable(f *testing.F) {
	f.Add("event_log")
	f.Add("sql; DROP TABLE")
	f.Fuzz(func(t *testing.T, name string) {
		cfg := DefaultConfig()
		cfg.Retention, cfg.MaxResponseBytes = time.Hour, 1024
		cfg.Table = name
		err := cfg.Validate()
		if err != nil && !errors.Is(err, idempotency.ErrInvalidConfig) {
			t.Fatal(err)
		}
		if err == nil && (len(name) == 0 || len(name) > 63) {
			t.Fatal("accepted table outside identifier length bounds")
		}
	})
}
