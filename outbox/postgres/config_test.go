package postgres

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/outbox"
)

func FuzzTable(f *testing.F) {
	f.Add("event_log")
	f.Add("sql; DROP TABLE")
	f.Fuzz(func(t *testing.T, name string) {
		cfg := DefaultConfig()
		cfg.MaxEventBytes = 1024
		cfg.Table = name
		err := cfg.Validate()
		if err != nil && !errors.Is(err, outbox.ErrInvalidConfig) {
			t.Fatal(err)
		}
		if err == nil && (len(name) == 0 || len(name) > 63) {
			t.Fatal("accepted table outside identifier length bounds")
		}
	})
}
