package main

import (
	"context"
	"errors"
	"log"

	adapter "github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/appconfig"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"appconfig": map[string]any{"instances": map[string]any{
		"approval": map[string]any{"application": "orders", "environment": "local"},
	}}}}, nil
}

func main() {
	ctx := context.Background()
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		log.Fatal(err)
	}
	type policy struct{ Required bool }
	_, err = appconfig.Open(ctx, snapshot, nil, appconfig.Config{Instance: "approval"}, adapter.Dependencies[policy]{})
	var invalid *adapter.ConfigError
	if !errors.As(err, &invalid) || invalid.Field != "profile" {
		log.Fatalf("expected a missing profile error: %v", err)
	}
}
