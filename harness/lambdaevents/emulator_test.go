package lambdaevents_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/lambdaevents"
	"github.com/skolldire/go-engine/aws/lambdaevents/lambdatest"
	"github.com/skolldire/go-engine/aws/queue"
)

func TestAWSEmulatorPollingAndLambdaContract(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify the polling half of the portable handler contract")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cfg := core.DefaultConfig()
	cfg.Endpoint, cfg.Region = endpoint, "us-east-1"
	session, err := core.Load(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	type traceKey struct{}
	extract := func(ctx context.Context, headers map[string]string) context.Context {
		return context.WithValue(ctx, traceKey{}, headers["traceparent"])
	}
	name := fmt.Sprintf("lambda-portable-%d", time.Now().UnixNano())
	client, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{ExtractHeaders: extract})
	if err != nil {
		t.Fatal(err)
	}
	created, err := client.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: &name})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := client.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl}); err != nil {
			t.Error(err)
		}
	}()
	const parent = "00-00000000000000000000000000000001-0000000000000002-01"
	type order struct{ ID int }
	value := order{ID: 42}
	id, err := queue.SendJSON(ctx, client, value, map[string]string{"traceparent": parent})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	handler := func(ctx context.Context, msg queue.Message[order]) error {
		calls++
		if msg.ID != id || msg.Body != value || ctx.Value(traceKey{}) != parent {
			t.Errorf("unexpected delivery: %+v", msg)
		}
		return nil
	}
	polling, stop := context.WithCancel(ctx)
	defer stop()
	opts := queue.DefaultConsumeOptions()
	opts.Poll = time.Second
	err = queue.ConsumeJSON(polling, client, func(ctx context.Context, msg queue.Message[order]) error {
		defer stop()
		return handler(ctx, msg)
	}, opts)
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(err, calls)
	}
	event, err := lambdatest.SQS("arn:aws:sqs:us-east-1:123456789012:"+name, value)
	if err != nil {
		t.Fatal(err)
	}
	event.Records[0].MessageId = id
	trace := parent
	event.Records[0].MessageAttributes = map[string]events.SQSMessageAttribute{"traceparent": {StringValue: &trace, DataType: "String"}}
	f := lambdaevents.SQS(handler, lambdaevents.SQSOptions{Config: lambdaevents.Config{Dependencies: lambdaevents.Dependencies{ExtractHeaders: extract}}})
	response, err := f(ctx, event)
	if err != nil || len(response.BatchItemFailures) != 0 || calls != 2 {
		t.Fatal(response, err, calls)
	}
}
