package memcached

import (
	"bytes"
	"context"
	"errors"
	"runtime/pprof"
	"testing"

	sdk "github.com/bradfitz/gomemcache/memcache"
)

func TestOpen(t *testing.T) {
	cfg := DefaultConfig()
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if c.Native().Timeout != cfg.Timeout || c.Native().MaxIdleConns != cfg.MaxIdleConns {
		t.Fatal("native client configuration does not match Config")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Ping(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestInvalidConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Servers = nil
	_, err := Open(t.Context(), cfg, Dependencies{})
	var configError *ConfigError
	if !errors.As(err, &configError) || configError.Field != "Servers" {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func FuzzConfigServer(f *testing.F) {
	f.Add("localhost:11211")
	f.Add("localhost:100000")
	f.Add("/tmp/memcached.sock")
	f.Fuzz(func(t *testing.T, server string) {
		cfg := DefaultConfig()
		cfg.Servers = []string{server}
		if err := cfg.Validate(); err != nil {
			var configError *ConfigError
			if !errors.As(err, &configError) {
				t.Fatalf("unexpected error type: %T", err)
			}
		}
	})
}

func TestBorrowed(t *testing.T) {
	cfg := DefaultConfig()
	borrowed := sdk.New("127.0.0.1:11211")
	defer func() { _ = borrowed.Close() }()
	c, err := Open(t.Context(), cfg, Dependencies{Client: borrowed})
	if err != nil {
		t.Fatal(err)
	}
	if c.owned || c.Native() != borrowed {
		t.Fatal("borrowed client must stay caller-owned")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNoGoroutineLeaks(t *testing.T) {
	t.Run("open and close", func(t *testing.T) {
		for range 12 {
			cfg := DefaultConfig()
			c, err := Open(t.Context(), cfg, Dependencies{})
			if err != nil {
				t.Fatal(err)
			}
			if err := c.Close(); err != nil {
				t.Fatal(err)
			}
		}
	})
	var report bytes.Buffer
	p := pprof.Lookup("goroutineleak")
	if p == nil {
		t.Fatal("goroutineleak profile unavailable")
	}
	if err := p.WriteTo(&report, 1); err != nil {
		t.Fatal(err)
	}
	if p.Count() != 0 {
		t.Fatal(report.String())
	}
}
