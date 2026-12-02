package firehose

import (
	"context"
	"errors"
	"testing"

	adapter "github.com/skolldire/go-engine/aws/firehose"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

type staticSource config.Document

func (s staticSource) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func TestOpenRequiresNamedStream(t *testing.T) {
	source := staticSource{
		"aws": map[string]any{"firehose": map[string]any{"instances": map[string]any{
			"orders": map[string]any{"stream_name": "invalid stream"},
			"other":  map[string]any{"stream_name": "other-stream"},
		}}},
	}
	snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Open(t.Context(), snapshot, nil, Config{Instance: "orders"})
	var invalid *adapter.ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "stream_name" {
		t.Fatalf("expected invalid stream from orders instance: %v", err)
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
