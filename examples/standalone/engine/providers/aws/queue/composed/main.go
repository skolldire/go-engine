package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
	awsqueue "github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/config"
	provider "github.com/skolldire/go-engine/engine/providers/aws/queue"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"queue": map[string]any{"instances": map[string]any{"pedidos": map[string]any{"name": "orders"}}}}}, nil
}
func main() {
	ctx := context.Background()
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		panic(err)
	}
	snapshot, err := loader.Load(ctx)
	if err != nil {
		panic(err)
	}
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "https://127.0.0.1:9297"})
	if err != nil {
		panic(err)
	}
	cfg := provider.DefaultConfig()
	cfg.Instance = "pedidos"
	q, err := provider.Open(ctx, snapshot, session, cfg, awsqueue.Dependencies{})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T\n", q)
}
