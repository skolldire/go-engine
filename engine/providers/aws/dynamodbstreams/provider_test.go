package dynamodbstreams

import (
	"context"
	"errors"
	"testing"

	adapter "github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

type staticSource config.Document

func (s staticSource) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func TestOpenRequiresNamedTable(t *testing.T) {
	source := staticSource{
		"aws": map[string]any{"dynamodbstreams": map[string]any{"instances": map[string]any{
			"orders": map[string]any{"table": "x"},
			"other":  map[string]any{"table": "orders-other"},
		}}},
	}
	snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Open(t.Context(), snapshot, nil, Config{Instance: "orders"})
	var invalid *adapter.ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "table" {
		t.Fatalf("expected invalid table from orders instance: %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Add("")
	f.Fuzz(func(t *testing.T, name string) {
		err := (Config{Instance: name}).Validate()
		if (err == nil) != (name != "") {
			t.Fatalf("invalid instance validation: %v", err)
		}
	})
}
