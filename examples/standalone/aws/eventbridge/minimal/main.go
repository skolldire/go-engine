package main

import (
	"context"
	"log"

	"github.com/skolldire/go-engine/aws/eventbridge/eventbridgetest"
)

func main() {
	publisher := eventbridgetest.New()
	if _, err := publisher.Publish(context.Background(), "order.created", struct {
		ID string `json:"id"`
	}{"42"}); err != nil {
		log.Fatal(err)
	}
}
