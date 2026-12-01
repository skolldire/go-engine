package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/function"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "http://localhost:4566"})
	check(err)
	client, err := function.New(session, function.DefaultConfig(), function.Dependencies{})
	check(err)
	fmt.Printf("%T\n", client)
}
