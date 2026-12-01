package main

import (
	"context"
	"log"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/aws/parameterstore"
)

type store struct{}

func (store) Get(context.Context, string) (string, error) { return "orders", nil }

func main() {
	ctx := context.Background()
	remote, err := parameterstore.New(parameterstore.Config{Bindings: map[string]string{"app.queue": "/orders/queue"}}, parameterstore.Dependencies{Store: store{}})
	if err != nil {
		log.Fatal(err)
	}
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{remote}})
	if err != nil {
		log.Fatal(err)
	}
	snapshot, err := loader.Load(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var queue string
	if err := snapshot.Decode("app.queue", &queue); err != nil || queue != "orders" {
		log.Fatalf("queue %q: %v", queue, err)
	}
}
