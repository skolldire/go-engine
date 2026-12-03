package sqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestNew(t *testing.T) {
	c := DefaultConfig()
	if _, err := New(nil, c); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("unexpected nil pool error: %v", err)
	}
	d, err := New(new(sql.DB), c)
	if err != nil || d.Name() != "sqlite" {
		t.Fatalf("unexpected constructor result: %v, %v", d, err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add(int64(0))
	f.Add(int64(-1))
	f.Fuzz(func(t *testing.T, n int64) {
		cfg := DefaultConfig()
		cfg.StartupTimeout = time.Duration(n)
		if err := cfg.Validate(); err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}

type rejectingConnector struct{}

func (rejectingConnector) Driver() driver.Driver { return nil }
func (rejectingConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("startup attempted to connect without the cancelled context")
}

func TestSetupContext(t *testing.T) {
	pool := sql.OpenDB(rejectingConnector{})
	defer func() { _ = pool.Close() }()
	d, err := New(pool, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	d.(interface{ SetStartupContext(context.Context) }).SetStartupContext(ctx)
	if _, err := gorm.Open(d, &gorm.Config{DisableAutomaticPing: true}); !errors.Is(err, context.Canceled) {
		t.Fatalf("setup lost cancellation: %v", err)
	}
}
