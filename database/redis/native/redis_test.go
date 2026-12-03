package redis

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	sdk "github.com/redis/go-redis/v9"
)

func TestOpen(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Password = "secret"
	cfg.TLS = TLSConfig{Enabled: true, ServerName: "redis.internal"}
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	opt := c.Native().Options()
	if opt.Addr != "localhost:6379" || opt.Password != cfg.Password || opt.PoolSize != cfg.PoolSize || !opt.ContextTimeoutEnabled || opt.MaxRetries != 0 {
		t.Fatal("configuration was not applied")
	}
	cfg.TLS.ServerName = "changed"
	if opt.TLSConfig.ServerName != "redis.internal" || opt.TLSConfig.MinVersion != tls.VersionTLS12 {
		t.Fatal("client should have its own TLS configuration with a TLS 1.2 floor")
	}
}

func TestInvalidConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Host = "secret@localhost:6379"
	_, err := Open(t.Context(), cfg, Dependencies{})
	var configError *ConfigError
	if !errors.As(err, &configError) || configError.Field != "Host" || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unexpected validation error: %v", err)
	}
	cfg = DefaultConfig()
	cfg.ReadTimeout = -time.Second
	if err := cfg.Validate(); !errors.As(err, &configError) || configError.Field != "ReadTimeout" {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func FuzzConfigHost(f *testing.F) {
	f.Add("localhost")
	f.Add("::1")
	f.Add("user:password@localhost:6379")
	f.Fuzz(func(t *testing.T, addr string) {
		cfg := DefaultConfig()
		cfg.Host = addr
		err := cfg.Validate()
		if err != nil {
			var configError *ConfigError
			if !errors.As(err, &configError) {
				t.Fatalf("unexpected error type: %T", err)
			}
		}
	})
}

func TestBorrowed(t *testing.T) {
	cfg := DefaultConfig()
	borrowed := sdk.NewClient(&sdk.Options{Addr: "127.0.0.1:6379"})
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

func TestDynamicCredentialsOptions(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnMaxLifetime = time.Minute
	provider := func(context.Context) (string, string, error) { return "app-user", "generated-secret", nil }
	client, err := Open(t.Context(), cfg, Dependencies{CredentialsProvider: provider})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	options := client.Native().Options()
	if options.CredentialsProviderContext == nil || options.ConnMaxLifetime != time.Minute {
		t.Fatal("dynamic credentials were not configured")
	}
	cfg.Password = "static-secret"
	if _, err := Open(t.Context(), cfg, Dependencies{CredentialsProvider: provider}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("conflict: %v", err)
	}
}
