package table

import (
	"context"

	"testing"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

type order struct {
	ID string `dynamo:"pk"`
}

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	instances := map[string]any{"default": map[string]any{"name": "orders"}}
	return config.Document{"aws": map[string]any{"table": map[string]any{"instances": instances}}}, nil
}

func TestOpen(t *testing.T) {
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open[order](ctx, snapshot, session, DefaultConfig(), adapter.Dependencies{}); err != nil {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("default")
	f.Fuzz(func(t *testing.T, alias string) {
		if err := (Config{Instance: alias}).Validate(); (err == nil) != (alias != "") {
			t.Fatal(err)
		}
	})
}
