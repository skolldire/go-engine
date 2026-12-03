package sagemaker

import (
	"context"
	"errors"
	"testing"

	adapter "github.com/skolldire/go-engine/aws/sagemaker"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

type staticSource config.Document

func (s staticSource) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func TestOpenRequiresNamedEndpoint(t *testing.T) {
	source := staticSource{
		"aws": map[string]any{"sagemaker": map[string]any{"instances": map[string]any{
			"orders": map[string]any{"endpoint_name": "invalid endpoint"},
			"other":  map[string]any{"endpoint_name": "other-endpoint"},
		}}},
	}
	snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Open(t.Context(), snapshot, nil, Config{Instance: "orders"})
	var invalid *adapter.ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "endpoint_name" {
		t.Fatalf("expected invalid endpoint from orders instance: %v", err)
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
