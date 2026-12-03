package inbox

import (
	"errors"
	"testing"
	"time"
)

func FuzzConfig(f *testing.F) {
	f.Add(int64(time.Hour), 256)
	f.Add(int64(0), 256)
	f.Fuzz(func(t *testing.T, nanos int64, limit int) {
		cfg := Config{Retention: time.Duration(nanos), MaxKeyBytes: limit}
		wantErr := nanos <= 0 || limit <= 0 || limit > 256
		if err := cfg.Validate(); errors.Is(err, ErrInvalidConfig) != wantErr {
			t.Fatalf("validation: %v", err)
		}
	})
}
