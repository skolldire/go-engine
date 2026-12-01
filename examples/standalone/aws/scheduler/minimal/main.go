package main

import (
	"context"
	"log"
	"time"

	"github.com/skolldire/go-engine/aws/scheduler/schedulertest"
)

func main() {
	ctx := context.Background()
	client := schedulertest.New()
	id, err := client.Schedule(ctx, "order-42", time.Now().Add(time.Minute), map[string]string{"order_id": "42"})
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Cancel(ctx, id); err != nil {
		log.Fatal(err)
	}
}
