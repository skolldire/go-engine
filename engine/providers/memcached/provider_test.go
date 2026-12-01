package memcached

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/config"
	adapter "github.com/skolldire/go-engine/database/memcached/native"
	"github.com/skolldire/go-engine/engine"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"memcached": map[string]any{"instances": map[string]any{"configured": map[string]any{}}}}, nil
}

func TestMissingInstance(t *testing.T) {
	ctx := t.Context()
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Open(ctx, snapshot, DefaultConfig(), adapter.Dependencies{})
	if !errors.Is(err, config.ErrSectionMissing) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("default")
	f.Fuzz(func(t *testing.T, name string) {
		err := (Config{Instance: name}).Validate()
		if (err == nil) != (name != "") {
			t.Fatal(err)
		}
	})
}
