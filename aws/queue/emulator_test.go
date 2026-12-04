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

func TestAWSEmulatorBatchConsumer(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify SQS batch operations")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cfg := core.DefaultConfig()
	cfg.Region, cfg.Endpoint = "us-east-1", endpoint
	session, err := core.Load(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("batch-orders-%d", time.Now().UnixNano())
	dead, err := New(session, Config{Name: name + "-dead"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	worker, stop := context.WithCancel(ctx)
	defer stop()
	var received, deleted, extended atomic.Int32
	source, err := New(session, Config{Name: name}, Dependencies{Wrap: func(operation string, call func(context.Context) error) func(context.Context) error {
		return func(ctx context.Context) error {
			err := call(ctx)
			if err != nil {
				return err
			}
			switch operation {
			case "receive messages":
				received.Add(1)
			case "acknowledge message batch":
				deleted.Add(1)
				stop()
			case "extend message visibility batch":
				extended.Add(1)
			}
			return nil
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range []*Client{source, dead} {
		created, err := client.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(client.cfg.Name)})
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if _, err := client.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl}); err != nil {
				t.Error(err)
			}
		}()
	}
	outgoing := make([]Outgoing, 10)
	for i := range outgoing {
		outgoing[i] = Outgoing{Body: []byte(fmt.Sprint(i)), Attributes: map[string]string{"kind": "order"}}
	}
	if _, err := source.SendBatch(ctx, outgoing); err != nil {
		t.Fatal(err)
	}
	opts := DefaultConsumeOptions()
	opts.Workers, opts.Poll, opts.Visibility = 10, time.Second, 2*time.Second
	opts.AckWindow = 250 * time.Millisecond
	opts.DeadLetter = func(ctx context.Context, record DeadLetterDelivery) error {
		_, err := dead.Send(ctx, record.Body, record.Attributes)
		return err
	}
	var handled atomic.Int32
	err = ConsumeJSON(worker, source, func(ctx context.Context, record Message[int]) error {
		handled.Add(1)
		timer := time.NewTimer(1300 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
		if record.Body == 2 {
			return Permanent(errors.New("invalid order"))
		}
		return nil
	}, opts)
	if !errors.Is(err, context.Canceled) || handled.Load() != 10 || received.Load() != 1 || deleted.Load() != 1 || extended.Load() == 0 {
		t.Fatalf("handled=%d receives=%d deletes=%d extensions=%d err=%v", handled.Load(), received.Load(), deleted.Load(), extended.Load(), err)
	}
	deadURL, err := dead.queueURL(ctx)
	if err != nil {
		t.Fatal(err)
	}
	result, err := dead.Raw().ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: aws.String(deadURL), WaitTimeSeconds: 2, MessageAttributeNames: []string{"All"}})
	if err != nil || len(result.Messages) != 1 || aws.ToString(result.Messages[0].Body) != "2" || stringAttributes(result.Messages[0].MessageAttributes)["kind"] != "order" {
		t.Fatal(result, err)
	}
}
