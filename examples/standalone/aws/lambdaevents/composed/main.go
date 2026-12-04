package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/queue/queuetest"
)

type order struct{ Quantity int }

func processOrder(_ context.Context, msg queue.Message[order]) error {
	if msg.Body.Quantity <= 0 {
		return queue.Permanent(errors.New("quantity must be positive"))
	}
	fmt.Printf("Processed %s: %d\n", msg.ID, msg.Body.Quantity)
	return nil
}

func runPolling(ctx context.Context, q queue.Queue) error {
	polling, stop := context.WithCancel(ctx)
	defer stop()
	return queue.ConsumeJSON(polling, q, func(ctx context.Context, msg queue.Message[order]) error {
		defer stop()
		return processOrder(ctx, msg)
	}, queue.DefaultConsumeOptions())
}

func main() {
	lambdaHandler := lambdaevents.SQS(processOrder, lambdaevents.SQSOptions{})
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		lambda.Start(lambdaHandler)
		return
	}
	ctx := context.Background()
	q := queuetest.New()
	value := order{Quantity: 42}
	if _, err := queue.SendJSON(ctx, q, value, nil); err != nil {
		panic(err)
	}
	if err := runPolling(ctx, q); !errors.Is(err, context.Canceled) {
		panic(err)
	}
	event, err := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:orders", value)
	if err != nil {
		panic(err)
	}
	response, err := lambdaHandler(ctx, event)
	if err != nil || len(response.BatchItemFailures) != 0 {
		panic(fmt.Sprint(response, err))
	}
}
