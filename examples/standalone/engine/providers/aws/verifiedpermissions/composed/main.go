package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/verifiedpermissions"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

func main() {
	store := os.Getenv("POLICY_STORE_ID")
	if store == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		log.Fatal(err)
	}
	doc := source{"aws": map[string]any{"verifiedpermissions": map[string]any{"instances": map[string]any{
		"orders": map[string]any{"policy_store_id": store},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		log.Fatal(err)
	}
	client, err := verifiedpermissions.Open(ctx, snapshot, session, verifiedpermissions.Config{Instance: "orders"}, adapter.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	decision, err := client.IsAuthorized(ctx, adapter.Request{
		Principal: adapter.EntityID{Type: "User", ID: "ana"},
		Action:    adapter.EntityID{Type: "Action", ID: "ReadOrder"},
		Resource:  adapter.EntityID{Type: "Order", ID: "one"},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(decision)
}
