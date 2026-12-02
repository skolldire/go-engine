package aws

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"session": map[string]any{"region": "us-east-1"}}}, nil
}

func TestLoad(t *testing.T) {
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := loader.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(t.Context(), snapshot, DefaultConfig())
	if err != nil || s.Region() != "us-east-1" {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("aws.session")
	f.Fuzz(func(t *testing.T, section string) {
		if err := (Config{Section: section}).Validate(); err != nil && !errors.Is(err, config.ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}

func TestRetryReads(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.InitialBackoff = time.Nanosecond
	wrap, err := RetryReads(cfg)
	if err != nil {
		t.Fatal(err)
	}
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name   string
		want   int
		invoke func(context.Context, *core.Session, core.Middleware, string, string, func(context.Context) (int, error)) (int, error)
	}{
		{"new read", 3, core.CallRead[int]},
		{"get item", 1, core.Call[int]},
	} {
		calls := 0
		_, err := row.invoke(t.Context(), session.WithMiddleware(wrap), nil, row.name, "resource", func(context.Context) (int, error) {
			calls++
			return 0, core.ErrThrottled
		})
		if calls != row.want || !errors.Is(err, core.ErrThrottled) {
			t.Fatalf("%s made %d calls: %v", row.name, calls, err)
		}
	}
}
