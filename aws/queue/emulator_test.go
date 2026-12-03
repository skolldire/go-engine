package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify an AWS Emulator queue")
	}
	ctx, stop := context.WithTimeout(t.Context(), time.Minute)
	defer stop()
	cfg := core.DefaultConfig()
	cfg.Region, cfg.Endpoint = "us-east-1", endpoint
	session, err := core.Load(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("l17-orders-%d", time.Now().UnixNano())
	type traceKey struct{}
	const traceParent = "00-00000000000000000000000000000001-0000000000000002-01"
	sentCtx := context.WithValue(ctx, traceKey{}, traceParent)
	q, err := New(session, Config{Name: name}, Dependencies{
		InjectHeaders: func(ctx context.Context, attrs map[string]string) map[string]string {
			if trace, ok := ctx.Value(traceKey{}).(string); ok {
				attrs["traceparent"] = trace
			}
			return attrs
		},
		ExtractHeaders: func(ctx context.Context, attrs map[string]string) context.Context {
			return context.WithValue(ctx, traceKey{}, attrs["traceparent"])
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	created, err := q.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := q.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl}); err != nil {
			t.Error(err)
		}
	}()
	if _, err := SendJSON(sentCtx, q, 21, map[string]string{"kind": "order"}); err != nil {
		t.Fatal(err)
	}
	consumeCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var received atomic.Int64
	opts := DefaultConsumeOptions()
	opts.Poll = time.Second
	opts.Visibility = 2 * time.Second
	if err := ConsumeJSON(consumeCtx, q, func(ctx context.Context, m Message[int]) error {
		if got := received.Add(1); m.Body != 21 || m.Attributes["kind"] != "order" || ctx.Value(traceKey{}) != traceParent || int64(m.ReceiveCount) != got {
			t.Errorf("wrong delivery: %+v", m)
			cancel()
			return nil
		}
		if received.Load() == 1 {
			return errors.New("transient handler failure")
		}
		cancel()
		return nil
	}, opts); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if received.Load() != 2 {
		t.Fatalf("got %d deliveries", received.Load())
	}
	out, err := q.Raw().ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: created.QueueUrl, WaitTimeSeconds: 3})
	if err != nil || len(out.Messages) != 0 {
		t.Fatalf("message wasn't acknowledged: %v", err)
	}
	batch := make([]Outgoing, 11)
	for i := range batch {
		batch[i].Body = []byte("another order")
	}
	results, err := q.SendBatch(ctx, batch)
	if err != nil || len(results) != 11 {
		t.Fatal(results, err)
	}
	for _, result := range results {
		if result.ID == "" || result.Err != nil {
			t.Fatal(result)
		}
	}

}

func TestAWSEmulatorDeadLetter(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify SQS redrive")
	}
	ctx, stop := context.WithTimeout(t.Context(), 30*time.Second)
	defer stop()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("l17-redrive-%d", time.Now().UnixNano())
	source, err := New(session, Config{Name: name}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	deadLetter, err := New(session, Config{Name: name + "-dlq"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	create := func(name string, attributes map[string]string) *string {
		t.Helper()
		out, err := source.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name), Attributes: attributes})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := source.Raw().DeleteQueue(cleanup, &sqs.DeleteQueueInput{QueueUrl: out.QueueUrl}); err != nil {
				t.Error(err)
			}
		})
		return out.QueueUrl
	}
	dlqURL := create(name+"-dlq", nil)
	arn, err := source.Raw().GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl: dlqURL, AttributeNames: []types.QueueAttributeName{types.QueueAttributeNameQueueArn},
	})
	if err != nil {
		t.Fatal(err)
	}
	redrive, err := json.Marshal(map[string]any{
		"deadLetterTargetArn": arn.Attributes[string(types.QueueAttributeNameQueueArn)],
		"maxReceiveCount":     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	create(name, map[string]string{string(types.QueueAttributeNameRedrivePolicy): string(redrive)})
	if _, err := SendJSON(ctx, source, 42, nil); err != nil {
		t.Fatal(err)
	}
	opts := DefaultConsumeOptions()
	opts.Visibility, opts.Poll = 2*time.Second, time.Second
	processing, cancel := context.WithCancel(ctx)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- ConsumeJSON(processing, source, func(context.Context, Message[int]) error {
			return errors.New("failed handler")
		}, opts)
	}()
	err = ConsumeJSON(processing, deadLetter, func(_ context.Context, msg Message[int]) error {
		if msg.Body != 42 {
			t.Errorf("got dead letter %+v", msg)
		}
		cancel()
		return nil
	}, opts)
	cancel()
	if sourceErr := <-result; !errors.Is(sourceErr, context.Canceled) {
		t.Error(sourceErr)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
