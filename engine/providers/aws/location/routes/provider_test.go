package routes

import (
	"context"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/location/routes"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

func FuzzConfig(f *testing.F) {
	f.Add("default")
	f.Add("")
	f.Fuzz(func(t *testing.T, name string) {
		if err := (Config{Instance: name}).Validate(); (err != nil) != (name == "") {
			t.Fatalf("unexpected validation result: %v", err)
		}
	})
}

type testSource config.Document

func (s testSource) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func TestOpenRequiresBothCoordinates(t *testing.T) {
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		label     string
		origin    map[string]any
		wantError bool
	}{
		{"zero coordinates", map[string]any{"latitude": 0, "longitude": 0}, false},
		{"missing longitude", map[string]any{"latitude": 0}, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			doc := testSource{"aws": map[string]any{"location": map[string]any{"routes": map[string]any{"instances": map[string]any{
				"delivery": map[string]any{"origin": tc.origin},
			}}}}}
			snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = Open(t.Context(), snapshot, session, Config{Instance: "delivery"}, adapter.Dependencies{})
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected profile result: %v", err)
			}
		})
	}
}
