package main

import "github.com/skolldire/go-engine/engine/providers/aws/dynamodbstreams"

func main() {
	if err := dynamodbstreams.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
