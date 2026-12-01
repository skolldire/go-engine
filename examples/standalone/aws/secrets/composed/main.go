package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/secrets"
)

func main() {
	session, err := core.Load(context.Background(), core.Config{Region: "us-east-1"})
	if err != nil {
		panic(err)
	}
	cfg := secrets.DefaultConfig()

	client, err := secrets.New(session, cfg, secrets.Dependencies{})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T\n", client)
}
