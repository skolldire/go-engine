package main

import (
	"context"
	"fmt"
	"github.com/skolldire/go-engine/aws/core"
)

func main() {
	settings := core.Config{Region: "us-east-1", Endpoint: "https://127.0.0.1:9297"}
	session, err := core.Load(context.Background(), settings)
	if err != nil {
		panic(err)
	}
	fmt.Println(session.Endpoint())
}
