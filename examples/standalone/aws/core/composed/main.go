package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
)

func main() {
	settings := core.Config{Region: "us-east-1", Endpoint: "http://localhost:4566"}
	session, err := core.Load(context.Background(), settings)
	if err != nil {
		panic(err)
	}
	fmt.Println(session.Endpoint())
}
