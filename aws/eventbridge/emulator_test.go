package eventbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
)

type traceKey struct{}

const testTraceparent = "00-12345678901234567890123456789012-1234567890123456-01"

type orderCreated struct {
	ID       string `json:"id"`
	Quantity int    `json:"quantity"`
}

func TestEventBridgeToSQS(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator EventBridge and SQS")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("go-engine-events-%d", time.Now().UnixNano())
	cfg := DefaultConfig()
	cfg.Bus, cfg.Source = name, "go-engine.orders"
	client, err := New(session, cfg, Dependencies{InjectHeaders: func(_ context.Context, headers map[string]string) map[string]string {
		headers["traceparent"] = testTraceparent
		return headers
	}})
	if err != nil {
		t.Fatal(err)
	}
	queues := sqs.NewFromConfig(session.Raw())
	queue, err := queues.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	registerCleanup(t, func(ctx context.Context) error {
		_, err := queues.DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: queue.QueueUrl})
		return err
	})
	attrs, err := queues.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl: queue.QueueUrl, AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn},
	})
	if err != nil {
		t.Fatal(err)
	}
	queueARN := attrs.Attributes[string(sqstypes.QueueAttributeNameQueueArn)]
	bus, err := client.Raw().CreateEventBus(ctx, &sdk.CreateEventBusInput{Name: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	if bus.EventBusArn == nil || queueARN == "" {
		t.Fatal("emulator did not identify the bus or queue")
	}
	registerCleanup(t, func(ctx context.Context) error {
		_, err := client.Raw().DeleteEventBus(ctx, &sdk.DeleteEventBusInput{Name: aws.String(name)})
		return err
	})
	const detailType = "order.created"
	rule, err := client.Raw().PutRule(ctx, &sdk.PutRuleInput{
		Name: aws.String(name), EventBusName: aws.String(name),
		EventPattern: aws.String(fmt.Sprintf(`{"source":[%q],"detail-type":[%q]}`, cfg.Source, detailType)),
	})
	if err != nil {
		t.Fatal(err)
	}
	registerCleanup(t, func(ctx context.Context) error {
		_, err := client.Raw().DeleteRule(ctx, &sdk.DeleteRuleInput{Name: aws.String(name), EventBusName: aws.String(name)})
		return err
	})
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"events.amazonaws.com"},"Action":"sqs:SendMessage","Resource":%q,"Condition":{"ArnEquals":{"aws:SourceArn":%q}}}]}`,
		queueARN, aws.ToString(rule.RuleArn))
	if _, err := queues.SetQueueAttributes(ctx, &sqs.SetQueueAttributesInput{
		QueueUrl: queue.QueueUrl, Attributes: map[string]string{string(sqstypes.QueueAttributeNamePolicy): policy},
	}); err != nil {
		t.Fatal(err)
	}
	targets, err := client.Raw().PutTargets(ctx, &sdk.PutTargetsInput{
		Rule: aws.String(name), EventBusName: aws.String(name),
		Targets: []types.Target{{Id: aws.String("orders-queue"), Arn: aws.String(queueARN)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if targets.FailedEntryCount != 0 {
		t.Fatal("emulator rejected the SQS rule target")
	}
	registerCleanup(t, func(ctx context.Context) error {
		_, err := client.Raw().RemoveTargets(ctx, &sdk.RemoveTargetsInput{
			Rule: aws.String(name), EventBusName: aws.String(name), Ids: []string{"orders-queue"},
		})
		return err
	})

	want := orderCreated{ID: "42", Quantity: 3}
	id, err := client.Publish(ctx, detailType, want)
	if err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		out, err := queues.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: queue.QueueUrl, WaitTimeSeconds: 1})
		if err != nil {
			t.Fatal(err)
		}
		for _, message := range out.Messages {
			var received Envelope[json.RawMessage]
			if err := json.Unmarshal([]byte(aws.ToString(message.Body)), &received); err != nil {
				t.Fatal(err)
			}
			handlerCtx, detail, err := DecodeDetail[orderCreated](ctx, received.Detail, func(ctx context.Context, headers map[string]string) context.Context {
				return context.WithValue(ctx, traceKey{}, headers["traceparent"])
			})
			if err != nil || detail != want || handlerCtx.Value(traceKey{}) != testTraceparent {
				t.Fatalf("detail = %+v, err = %v", detail, err)
			}
			if received.ID != id || received.Source != cfg.Source || received.DetailType != detailType {
				t.Fatalf("unexpected delivered event: %+v", received)
			}
			if _, err := queues.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: queue.QueueUrl, ReceiptHandle: message.ReceiptHandle}); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("EventBridge event did not reach SQS")
}

func registerCleanup(t *testing.T, cleanup func(context.Context) error) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := cleanup(ctx); err != nil {
			t.Error(err)
		}
	})
}
