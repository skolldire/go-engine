package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/elasticache"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	host := os.Getenv("ELASTICACHE_HOST")
	if host == "" {
		return nil
	}
	ctx := context.Background()
	doc := source{"redis": map[string]any{"instances": map[string]any{"cache": map[string]any{
		"host": host, "username": os.Getenv("ELASTICACHE_USER"), "cache_name": os.Getenv("ELASTICACHE_NAME"),
		"tls": map[string]any{"ca_file": os.Getenv("ELASTICACHE_CA_FILE")},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		return err
	}
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	client, err := elasticache.Open(ctx, snapshot, session, elasticache.Config{Instance: "cache"})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, client.Close()) }()
	return client.Ping(ctx)
}
