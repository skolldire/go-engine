package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/opensearch"
)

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
	orders, err := opensearch.New[Order](session, opensearch.Config{Endpoint: endpoint, Index: "orders"}, opensearch.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	if err := orders.Index(ctx, "sample-order", Order{SKU: "cafetera"}); err != nil {
		log.Fatal(err)
	}
	hits, err := orders.Search(ctx, opensearch.Query{Text: "cafetera", Field: "sku"})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Search returned %d hits", len(hits))
}
