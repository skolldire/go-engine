package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/queue"
)

func main() {
	handler := lambdaevents.SQS(func(_ context.Context, msg queue.Message[int]) error {
		if msg.Body < 1 {
			return queue.Permanent(os.ErrInvalid)
		}
		return nil
	}, lambdaevents.SQSOptions{})
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		lambda.Start(handler)
	}
}
