package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/auth"
	"github.com/skolldire/go-engine/aws/core"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: "https://127.0.0.1:9297"})
	check(err)
	client, err := auth.New(session, auth.Config{Pool: "customers", App: "web"}, auth.Dependencies{})
	check(err)
	fmt.Printf("%T\n", client)
}
