package main

import (
	"context"
	"log"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/sagemaker"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"aws": map[string]any{"sagemaker": map[string]any{"instances": map[string]any{
		"escalation": map[string]any{"endpoint_name": "support-escalation"},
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
	if _, err := sagemaker.Open(ctx, settings, session, sagemaker.Config{Instance: "escalation"}); err != nil {
		log.Fatal(err)
	}
}
