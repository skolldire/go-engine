package main

import (
	"context"
	"log"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/firehose"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"firehose": map[string]any{"instances": map[string]any{
		"archive": map[string]any{"stream_name": "order-archive"},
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
	if _, err := firehose.Open(ctx, settings, session, firehose.Config{Instance: "archive"}); err != nil {
		log.Fatal(err)
	}
}
