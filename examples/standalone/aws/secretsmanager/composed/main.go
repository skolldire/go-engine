package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/secretsmanager"
	"github.com/skolldire/go-engine/config"
)

type local string

func (name local) Load(context.Context) (config.Document, error) {
	return config.Document{"database": map[string]any{"password": "${secret:" + string(name) + "}"}}, nil
}

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
	if err != nil {
		log.Fatal(err)
	}
	reader, err := secretsmanager.New(session, secretsmanager.DefaultConfig(), secretsmanager.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	name := os.Getenv("GO_ENGINE_EXAMPLE_SECRET")
	sources := []config.Source{}
	if name != "" {
		sources = append(sources, local(name))
	}
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: sources, Resolver: reader})
	if err != nil {
		log.Fatal(err)
	}
	snapshot, err := loader.Load(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if name != "" {
		var password string
		if err := snapshot.Decode("database.password", &password); err != nil {
			log.Fatal(err)
		}
	}
}
