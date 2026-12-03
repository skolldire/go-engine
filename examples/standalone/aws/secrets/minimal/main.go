package main

import (
	"context"
	"github.com/skolldire/go-engine/aws/secrets"
	"github.com/skolldire/go-engine/aws/secrets/secretstest"
)

func main() {
	ctx := context.Background()
	port := secretstest.New(map[string]string{"order": "42"})

	_, err := secrets.GetJSON[int](ctx, port, "order")
	if err != nil {
		panic(err)
	}
}
