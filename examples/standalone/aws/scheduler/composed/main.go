package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/scheduler"
)

func main() {
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	cfg := scheduler.DefaultConfig()
	cfg.QueueARN = "arn:aws:sqs:us-east-1:123456789012:orders"
	cfg.RoleARN = "arn:aws:iam::123456789012:role/scheduler"
	queueARN, roleARN := os.Getenv("GO_ENGINE_SCHEDULER_QUEUE_ARN"), os.Getenv("GO_ENGINE_SCHEDULER_ROLE_ARN")
	if queueARN != "" && roleARN != "" {
		cfg.QueueARN, cfg.RoleARN = queueARN, roleARN
	}
	client, err := scheduler.New(session, cfg, scheduler.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	if queueARN != "" && roleARN != "" {
		_, err := client.Schedule(ctx, "order-42", time.Now().Add(time.Minute), map[string]string{"order_id": "42"})
		if err != nil {
			log.Fatal(err)
		}
	}
}
