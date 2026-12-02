package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/verifiedpermissions"
)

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
	client, err := verifiedpermissions.New(session, verifiedpermissions.Config{PolicyStoreID: store}, verifiedpermissions.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	decision, err := client.IsAuthorized(ctx, verifiedpermissions.Request{
		Principal: verifiedpermissions.EntityID{Type: "User", ID: "ana"},
		Action:    verifiedpermissions.EntityID{Type: "Action", ID: "ReadOrder"},
		Resource:  verifiedpermissions.EntityID{Type: "Order", ID: "one"},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(decision)
}
