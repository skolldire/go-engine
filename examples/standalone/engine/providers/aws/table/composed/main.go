package main

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	provider "github.com/skolldire/go-engine/engine/providers/aws/table"
)

type order struct {
	ID string `dynamo:"pk"`
}

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	instances := map[string]any{"default": map[string]any{"name": "orders"}}
	return config.Document{"aws": map[string]any{"table": map[string]any{"instances": instances}}}, nil
}

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "https://127.0.0.1:9297"})
	if err != nil {
		panic(err)
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		panic(err)
	}
	if _, err := provider.Open[order](ctx, snapshot, session, provider.DefaultConfig(), adapter.Dependencies{}); err != nil {
		panic(err)
	}
}
