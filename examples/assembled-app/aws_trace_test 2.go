package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	eventbridgeSDK "github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/aws/queue"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestAWSMessagingTrace(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator EventBridge, SQS and Kinesis")
	}
	for _, transport := range []struct {
		name string
		run  func(*testing.T, context.Context, *core.Session, trace.Tracer)
	}{
		{"EventBridgeToSQS", traceEventBridgeToSQS},
		{"Kinesis", traceKinesis},
	} {
		t.Run(transport.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
			if err != nil {
				t.Fatal(err)
			}
			spans := tracetest.NewSpanRecorder()
			provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
			deliveryCleanup(t, provider.Shutdown)
			transport.run(t, ctx, session, provider.Tracer("aws.messaging.integration"))

			ended := spans.Ended()
			if len(ended) != 2 {
				t.Fatalf("recorded %d spans, want producer and consumer", len(ended))
			}
			producer, consumer := ended[0], ended[1]
			if producer.SpanKind() != trace.SpanKindProducer || consumer.SpanKind() != trace.SpanKindConsumer ||
				consumer.SpanContext().TraceID() != producer.SpanContext().TraceID() ||
				consumer.Parent().SpanID() != producer.SpanContext().SpanID() || !consumer.Parent().IsRemote() {
				t.Fatalf("consumer trace %s and parent %v, want remote producer %v",
					consumer.SpanContext().TraceID(), consumer.Parent(), producer.SpanContext())
			}
		})
	}
}

func traceEventBridgeToSQS(t *testing.T, ctx context.Context, session *core.Session, tracer trace.Tracer) {
	t.Helper()
	name := fmt.Sprintf("event-trace-%d", time.Now().UnixNano())
	bus, err := eventbridge.New(session, eventbridge.Config{Bus: name, Source: "assembled-app.orders"},
		eventbridge.Dependencies{InjectHeaders: orderTrace.Inject})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bus.Raw().CreateEventBus(ctx, &eventbridgeSDK.CreateEventBusInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := bus.Raw().DeleteEventBus(ctx, &eventbridgeSDK.DeleteEventBusInput{Name: &name})
		return err
	})
	q, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	created, err := q.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: &name})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := q.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl})
		return err
	})
	provisionEventTarget(t, ctx, session, bus.Raw(), name, name, aws.ToString(created.QueueUrl), orderSavedType)

	want := orderInput{SKU: "book", Quantity: 3}
	sendCtx, producer := tracer.Start(ctx, "publish event", trace.WithSpanKind(trace.SpanKindProducer))
	id, err := bus.Publish(sendCtx, orderSavedType, want)
	producer.End()
	if err != nil {
		t.Fatal(err)
	}
	receiveCtx, stop := context.WithCancel(ctx)
	defer stop()
	err = queue.ConsumeJSON(receiveCtx, q, func(ctx context.Context, message queue.Message[eventbridge.Envelope[json.RawMessage]]) error {
		defer stop()
		envelope := message.Body
		handlerCtx, got, err := eventbridge.DecodeDetail[orderInput](ctx, envelope.Detail, orderTrace.Extract)
		if err != nil || envelope.ID != id || envelope.DetailType != orderSavedType || got != want {
			t.Errorf("unexpected EventBridge delivery: event=%+v detail=%+v err=%v", envelope, got, err)
			return nil
		}
		_, consumer := tracer.Start(handlerCtx, "consume event", trace.WithSpanKind(trace.SpanKindConsumer))
		consumer.End()
		return nil
	}, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("consume SQS: %v", err)
	}
}

func traceKinesis(t *testing.T, ctx context.Context, session *core.Session, tracer trace.Tracer) {
	t.Helper()
	cfg := kinesis.DefaultConfig()
	cfg.Name = fmt.Sprintf("stream-trace-%d", time.Now().UnixNano())
	provisionOrderStream(t, ctx, session, cfg.Name)
	publisher, err := kinesis.NewWithDependencies(session, cfg, kinesis.Dependencies{InjectHeaders: orderTrace.Inject})
	if err != nil {
		t.Fatal(err)
	}
	stream, err := kinesis.NewWithDependencies(session, cfg, kinesis.Dependencies{ExtractHeaders: orderTrace.Extract})
	if err != nil {
		t.Fatal(err)
	}
	want := orderInput{SKU: "book", Quantity: 3}
	sendCtx, producer := tracer.Start(ctx, "write record", trace.WithSpanKind(trace.SpanKindProducer))
	position, err := kinesis.PublishJSON(sendCtx, publisher, "42", want)
	producer.End()
	if err != nil {
		t.Fatal(err)
	}
	receiveCtx, stop := context.WithCancel(ctx)
	defer stop()
	err = kinesis.Consume(receiveCtx, stream, nil, func(ctx context.Context, record kinesis.Record[orderInput]) error {
		defer stop()
		if record.Key != "42" || record.Position != position || record.Value != want {
			t.Errorf("unexpected Kinesis record: %+v", record)
			return nil
		}
		_, consumer := tracer.Start(ctx, "consume record", trace.WithSpanKind(trace.SpanKindConsumer))
		consumer.End()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("consume Kinesis: %v", err)
	}
}
