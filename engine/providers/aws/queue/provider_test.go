package queue

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	awsqueue "github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/config"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{
		"queue": map[string]any{"instances": map[string]any{
			"pedidos": map[string]any{"name": "orders"},
		}},
	}}, nil
}

func TestOpen(t *testing.T) {
	ctx := t.Context()
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := loader.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Instance = "pedidos"
	if _, err := Open(ctx, snapshot, session, cfg, awsqueue.Dependencies{}); err != nil {
		t.Fatal(err)
	}
	cfg.Instance = "missing"
	if _, err := Open(ctx, snapshot, session, cfg, awsqueue.Dependencies{}); !errors.Is(err, config.ErrSectionMissing) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("pedidos", 1)
	f.Add("", 0)
	f.Fuzz(func(t *testing.T, alias string, workers int) {
		err := (Config{Instance: alias, Workers: workers}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
