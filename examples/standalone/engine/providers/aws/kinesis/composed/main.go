package main

import (
	"context"
	"log"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/kinesis"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"kinesis": map[string]any{"instances": map[string]any{
		"changes": map[string]any{"name": "order-changes"},
	}}}}, nil
}

func main() {
	ctx := context.Background()
	settings, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		log.Fatal(err)
	}
	session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := kinesis.Open(ctx, settings, session, kinesis.Config{Instance: "changes"}); err != nil {
		log.Fatal(err)
	}
}
