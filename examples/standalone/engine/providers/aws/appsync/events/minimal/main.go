package main

import "github.com/skolldire/go-engine/engine/providers/aws/appsync/events"

func main() {
	if err := events.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
