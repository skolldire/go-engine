package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/sts"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	roleARN := os.Getenv("UPLOAD_ROLE_ARN")
	if roleARN == "" {
		return
	}
	ctx := context.Background()
	base, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	doc := source{"aws": map[string]any{"sts": map[string]any{"instances": map[string]any{
		"uploads": map[string]any{"role_arn": roleARN},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		log.Fatal(err)
	}
	session, err := sts.Open(ctx, snapshot, base, sts.Config{Instance: "uploads"})
	if err != nil {
		log.Fatal(err)
	}
	log.Print("Role session established in ", session.Region())
}
