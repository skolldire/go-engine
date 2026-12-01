package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
)

type order struct {
	ID   string `dynamo:"pk"`
	Item string
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "http://localhost:4566"})
	check(err)
	client, err := table.New[order](session, table.Config{Name: "orders"}, table.Dependencies{})
	check(err)
	fmt.Printf("%T\n", client)
}
