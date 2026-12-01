package engine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/skolldire/go-engine/config"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

type workerConfig struct {
	Name  string `mapstructure:"name"`
	Limit int    `mapstructure:"limit"`
}

func TestNamedInstanceKeepsDefaultsAndRejectsInjection(t *testing.T) {
	snap, err := Load(t.Context(), DefaultConfig(), Dependencies{Sources: []config.Source{
		source{"aws": map[string]any{"queue": map[string]any{"instances": map[string]any{
			"orders":  map[string]any{"name": "orders-live"},
			"billing": map[string]any{"name": "billing-live"},
		}}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	names, err := InstanceNames(snap, "aws.queue")
	if err != nil || !reflect.DeepEqual(names, []string{"billing", "orders"}) {
		t.Fatalf("names=%v err=%v", names, err)
	}
	cfg := workerConfig{Limit: 2}
	if err := DecodeInstance(snap, "aws.queue", "orders", &cfg); err != nil || cfg != (workerConfig{Name: "orders-live", Limit: 2}) {
		t.Fatalf("config=%+v err=%v", cfg, err)
	}
	if err := DecodeInstance(snap, "aws.queue", "unknown", &cfg); !errors.Is(err, config.ErrSectionMissing) {
		t.Fatal(err)
	}
	if err := DecodeInstance(snap, "aws.queue", "orders.name", &cfg); !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzInstanceName(f *testing.F) {
	f.Add("orders")
	f.Add("orders.route")
	f.Add("Ö")
	f.Fuzz(func(t *testing.T, name string) {
		err := DecodeInstance(new(config.Snapshot), "queue", name, &workerConfig{})
		if err == nil || (!errors.Is(err, config.ErrSectionMissing) && !errors.Is(err, config.ErrInvalidConfig)) {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
