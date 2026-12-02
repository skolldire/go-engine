package main

import "github.com/skolldire/go-engine/aws/appsync/events"

func main() {
	if err := (events.Config{Endpoint: "https://example.appsync-api.us-east-1.amazonaws.com"}).Validate(); err != nil {
		panic(err)
	}
}
