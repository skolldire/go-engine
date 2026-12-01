package kafka

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	broker "github.com/skolldire/go-engine/messaging/kafka"
)

type document config.Document

func (d document) Load(context.Context) (config.Document, error) {
	return config.Document(d), nil
}

func TestNamedProvider(t *testing.T) {
	snap, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{
		Sources: []config.Source{document{ConfigKey: map[string]any{"instances": map[string]any{
			"orders":     map[string]any{"brokers": []any{"localhost:9092"}, "topic": "orders"},
			"unselected": map[string]any{"unknown": "ignored when not selected"},
		}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(snap, "orders", broker.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := New(snap, "missing", broker.Dependencies{}); !errors.Is(err, config.ErrSectionMissing) {
		t.Fatal(err)
	}
	if _, err := New(snap, "unselected", broker.Dependencies{}); !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzInstanceName(f *testing.F) {
	f.Add("orders")
	f.Add("orders.injected")
	f.Fuzz(func(t *testing.T, name string) {
		_, err := New(new(config.Snapshot), name, broker.Dependencies{})
		if !errors.Is(err, config.ErrInvalidConfig) && !errors.Is(err, config.ErrSectionMissing) {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
