package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/opensearch"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/opensearch"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

type Order struct {
	SKU string `json:"sku"`
}

func main() {
	endpoint := os.Getenv("OPENSEARCH_ENDPOINT")
	if endpoint == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	doc := source{"aws": map[string]any{"opensearch": map[string]any{"instances": map[string]any{
		"orders-search": map[string]any{"endpoint": endpoint, "index": "orders"},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		log.Fatal(err)
	}
	orders, err := opensearch.Open[Order](ctx, snapshot, session, opensearch.Config{Instance: "orders-search"}, adapter.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	hits, err := orders.Search(ctx, adapter.Query{Text: "cafetera", Field: "sku"})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Search returned %d hits", len(hits))
}
