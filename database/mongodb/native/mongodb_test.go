package mongodb

import (
	"bytes"
	"context"
	"errors"
	"runtime/pprof"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestOpen(t *testing.T) {
	cfg := DefaultConfig()
	cfg.URI = "mongodb://127.0.0.1:27017/?directConnection=true"
	cfg.Database = "orders"
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Disconnect(t.Context()) }()
	if c.Database().Name() != "orders" || c.Collection("events").Name() != "events" || c.Native() == nil {
		t.Fatal("configured database or collection not available")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Ping(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestInvalidConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.URI = "mongodb://user:secret@localhost:bad"
	cfg.Database = "orders"
	_, err := Open(t.Context(), cfg, Dependencies{})
	var configError *ConfigError
	if !errors.As(err, &configError) || configError.Field != "URI" || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func FuzzConfigURI(f *testing.F) {
	f.Add("mongodb://localhost:27017")
	f.Add("mongodb+srv://db.example.invalid")
	f.Add("postgresql://secret@localhost")
	f.Fuzz(func(t *testing.T, uri string) {
		cfg := DefaultConfig()
		cfg.URI = uri
		cfg.Database = "orders"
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
	cfg.URI = "mongodb://127.0.0.1:27017"
	cfg.Database = "borrowed"
	borrowed, err := mongo.Connect(t.Context(), options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = borrowed.Disconnect(t.Context()) }()
	c, err := Open(t.Context(), cfg, Dependencies{Client: borrowed})
	if err != nil {
		t.Fatal(err)
	}
	if c.owned || c.Native() != borrowed {
		t.Fatal("borrowed client must stay caller-owned")
	}
	if err := c.Disconnect(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestNoGoroutineLeaks(t *testing.T) {
	t.Run("open and close", func(t *testing.T) {
		for range 12 {
			cfg := DefaultConfig()
			cfg.URI = "mongodb://127.0.0.1:27017"
			cfg.Database = "borrowed"
			c, err := Open(t.Context(), cfg, Dependencies{})
			if err != nil {
				t.Fatal(err)
			}
			if err := c.Disconnect(t.Context()); err != nil {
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
