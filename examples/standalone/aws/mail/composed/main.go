package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/mail"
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
	client, err := mail.New(session, mail.Config{From: "orders@example.com"}, mail.Dependencies{})
	check(err)
	fmt.Printf("%T\n", client)
}
