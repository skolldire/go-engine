package rds

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/postgres"
	"github.com/skolldire/go-engine/engine"
)

type testSource config.Document

func (s testSource) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func testSnapshot(t *testing.T, settings map[string]any) *config.Snapshot {
	t.Helper()
	snapshot, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{
		testSource{"sql": map[string]any{"instances": map[string]any{"rds-check": settings}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestRequiresVerifiedTLS(t *testing.T) {
	snapshot := testSnapshot(t, map[string]any{"tls_mode": "require"})
	_, err := Open(t.Context(), snapshot, nil, Config{Instance: "rds-check"}, postgres.Dependencies{})
	var invalid *ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "tls_mode" {
		t.Fatalf("TLS downgrade accepted: %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("rds-check")
	f.Add("")
	f.Fuzz(func(t *testing.T, name string) {
		if err := (Config{Instance: name}).Validate(); (err == nil) != (name != "") {
			t.Fatalf("invalid selection: %v", err)
		}
	})
}
