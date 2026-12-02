package main

import "github.com/skolldire/go-engine/aws/dynamodbstreams"

func main() {
	cfg := dynamodbstreams.DefaultConfig()
	cfg.Table = "assembled-app-orders"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
