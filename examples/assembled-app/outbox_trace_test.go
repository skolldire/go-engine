package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/outbox"
	outboxsqlite "github.com/skolldire/go-engine/outbox/sqlite"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestOutboxTraceToSQS(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator SQS")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	q := openTraceQueue(t, ctx, endpoint)
	pool := openTraceOutbox(t)
	spans := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	tracer := provider.Tracer("outbox.integration")

	producerCtx, producer := tracer.Start(ctx, "enqueue order", trace.WithSpanKind(trace.SpanKindProducer))
	headers := orderTrace.Inject(producerCtx, nil)
	const orderID = "order-42"
	err := pool.Tx(producerCtx, nil, func(ctx context.Context, tx *sql.Tx) error {
		writer, err := outboxsqlite.NewWriter(tx, outboxsqlite.DefaultConfig())
		if err != nil {
			return err
		}
		event := outbox.Event{ID: orderID, Topic: "order.saved", Headers: headers}
		return outbox.AppendJSON(ctx, writer, event, orderID)
	})
	producer.End()
	if err != nil {
		t.Fatal(err)
	}

	runTraceRelay(t, ctx, pool, q)
	consumeCtx, stopConsumer := context.WithCancel(ctx)
	defer stopConsumer()
	err = queue.ConsumeJSON(consumeCtx, q, func(ctx context.Context, msg queue.Message[string]) error {
		_, consumer := tracer.Start(ctx, "consume order", trace.WithSpanKind(trace.SpanKindConsumer))
		consumer.End()
		if msg.Body != orderID || headers["traceparent"] == "" || msg.Attributes["traceparent"] != headers["traceparent"] {
			t.Errorf("order or traceparent changed in transit: %+v", msg)
		}
		stopConsumer()
		return nil
	}, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("consume order: %v", err)
	}

	ended := spans.Ended()
	if len(ended) != 2 {
		t.Fatalf("recorded %d spans, want producer and consumer", len(ended))
	}
	sent, received := ended[0].SpanContext(), ended[1]
	if received.SpanContext().TraceID() != sent.TraceID() ||
		received.Parent().SpanID() != sent.SpanID() || !received.Parent().IsRemote() {
		t.Fatalf("consumer trace = %s, parent = %v, want remote producer %v",
			received.SpanContext().TraceID(), received.Parent(), sent)
	}
}

func openTraceQueue(t *testing.T, ctx context.Context, endpoint string) *queue.Client {
	t.Helper()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("outbox-trace-%d", time.Now().UnixNano())
	client, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{ExtractHeaders: orderTrace.Extract})
	if err != nil {
		t.Fatal(err)
	}
	created, err := client.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := client.Raw().DeleteQueue(cleanup, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl}); err != nil {
			t.Error(err)
		}
	})
	return client
}

func openTraceOutbox(t *testing.T) *atomic.Pool {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(t.Context(), outboxsqlite.Schema()); err != nil {
		t.Fatal(err)
	}
	pool, err := atomic.Borrow(db)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

func runTraceRelay(t *testing.T, ctx context.Context, pool *atomic.Pool, q *queue.Client) {
	t.Helper()
	settings := outboxsqlite.DefaultStoreConfig()
	store, err := outboxsqlite.NewStore(pool, settings)
	if err != nil {
		t.Fatal(err)
	}
	cfg := outbox.Config{
		BatchSize: 1, MaxAttempts: 1, LeaseDuration: store.LeaseDuration(), LeaseMargin: time.Second,
		PublishTimeout: 5 * time.Second, AckTimeout: 2 * time.Second, PollInterval: 20 * time.Millisecond,
		MaxEventBytes: outboxsqlite.DefaultConfig().MaxEventBytes,
	}
	relayCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- outbox.Dispatch(relayCtx, cfg, outbox.Dependencies{
			Store: store,
			Publisher: outbox.PublisherFunc(func(ctx context.Context, event outbox.Event) error {
				ctx = orderTrace.Extract(ctx, event.Headers)
				_, err := q.Send(ctx, event.Body, event.Headers)
				return err
			}),
			NextAttempt: func(int, error) (time.Time, bool) { return time.Time{}, true },
		})
	}()
	t.Cleanup(func() {
		stop()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("relay stopped: %v", err)
		}
	})
}
