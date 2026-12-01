package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/skolldire/go-engine/inbox"
)

func FuzzTable(f *testing.F) {
	f.Add("event_log")
	f.Add("sql; DROP TABLE")
	f.Fuzz(func(t *testing.T, name string) {
		cfg := DefaultConfig()
		cfg.Retention = time.Hour
		cfg.Table = name
		err := cfg.Validate()
		if err != nil && !errors.Is(err, inbox.ErrInvalidConfig) {
			t.Fatal(err)
		}
		if err == nil && (len(name) == 0 || len(name) > 63) {
			t.Fatal("accepted table outside identifier length bounds")
		}
	})
}
