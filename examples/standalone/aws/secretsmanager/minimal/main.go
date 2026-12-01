package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/secretsmanager"
)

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
	if name := os.Getenv("GO_ENGINE_EXAMPLE_SECRET"); name != "" {
		if _, err := reader.Get(ctx, name); err != nil {
			log.Fatal(err)
		}
	}
}
