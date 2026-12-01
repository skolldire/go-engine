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
	for action, want := range map[string]int{"get parameter": 3, "send message": 1} {
		calls := 0
		err := wrap(action, func(context.Context) error {
			calls++
			return core.ErrThrottled
		})(t.Context())
		if calls != want || !errors.Is(err, core.ErrThrottled) {
			t.Fatalf("%s made %d calls: %v", action, calls, err)
		}
	}
}
