package messagingtrace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	wire "github.com/segmentio/kafka-go"
	"github.com/skolldire/go-engine/messaging/kafka"
	"github.com/skolldire/go-engine/messaging/rabbitmq"
	"github.com/skolldire/go-engine/telemetry/otel"
	"go.opentelemetry.io/otel/propagation"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestKafkaTrace(t *testing.T) {
	broker := os.Getenv("GO_ENGINE_TEST_KAFKA_ADDR")
	if broker == "" {
		t.Skip("requires Kafka")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	topic := fmt.Sprintf("go-engine-trace-%d", time.Now().UnixNano())
	transport := new(wire.Transport)
	defer transport.CloseIdleConnections()
	admin := &wire.Client{Addr: wire.TCP(broker), Transport: transport}
	created, err := admin.CreateTopics(ctx, &wire.CreateTopicsRequest{Topics: []wire.TopicConfig{
		{Topic: topic, NumPartitions: 1, ReplicationFactor: 1},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := created.Errors[topic]; err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := admin.DeleteTopics(cleanup, &wire.DeleteTopicsRequest{Topics: []string{topic}})
		if err != nil {
			t.Error(err)
		}
	}()
	cfg := kafka.DefaultConfig()
	cfg.Brokers, cfg.Topic, cfg.GroupID = []string{broker}, topic, topic
	for {
		offsets, err := admin.OffsetFetch(ctx, &wire.OffsetFetchRequest{GroupID: topic, Topics: map[string][]int{topic: {0}}})
		if err == nil && offsets.Error == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("Kafka group coordinator unavailable", ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}

	carrier := otel.MessagePropagation{Propagator: propagation.TraceContext{}}
	producer, err := kafka.New(cfg, kafka.Dependencies{InjectHeaders: carrier.Inject})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = producer.Close() }()
	consumer, err := kafka.New(cfg, kafka.Dependencies{ExtractHeaders: carrier.Extract})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = consumer.Close() }()
	verifyTrace(t, ctx, func(ctx context.Context) error {
		return producer.Publish(ctx, kafka.Message{Value: []byte("order")})
	}, func(ctx context.Context, receive func(context.Context, string) error) error {
		return consumer.Subscribe(ctx, func(ctx context.Context, msg kafka.Message) error {
			return receive(ctx, msg.Headers["traceparent"])
		})
	})
}

func TestRabbitMQTrace(t *testing.T) {
	address := os.Getenv("GO_ENGINE_TEST_RABBITMQ_URL")
	if address == "" {
		t.Skip("requires RabbitMQ")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cfg := rabbitmq.DefaultConfig()
	cfg.URL = address
	queue := fmt.Sprintf("go-engine-trace-%d", time.Now().UnixNano())
	carrier := otel.MessagePropagation{Propagator: propagation.TraceContext{}}
	producer, err := rabbitmq.New(cfg, rabbitmq.Dependencies{InjectHeaders: carrier.InjectAMQP})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = producer.Close() }()
	consumer, err := rabbitmq.New(cfg, rabbitmq.Dependencies{ExtractHeaders: carrier.ExtractAMQP})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = consumer.Close() }()
	if err := producer.WithChannel(ctx, func(ch *amqp.Channel) error {
		_, err := ch.QueueDeclare(queue, false, false, false, false, nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := producer.WithChannel(cleanup, func(ch *amqp.Channel) error {
			_, err := ch.QueueDelete(queue, false, false, false)
			return err
		}); err != nil {
			t.Error(err)
		}
	}()
	verifyTrace(t, ctx, func(ctx context.Context) error {
		return producer.Publish(ctx, rabbitmq.Message{RoutingKey: queue, Body: []byte("order")})
	}, func(ctx context.Context, receive func(context.Context, string) error) error {
		return consumer.Consume(ctx, queue, rabbitmq.Requeue, func(ctx context.Context, msg rabbitmq.Delivery) error {
			value, _ := msg.Headers["traceparent"].(string)
			return receive(ctx, value)
		})
	})
}

func verifyTrace(t *testing.T, ctx context.Context, publish func(context.Context) error, consume func(context.Context, func(context.Context, string) error) error) {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	provider := sdk.NewTracerProvider(sdk.WithSpanProcessor(recorder))
	defer func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	tracer := provider.Tracer("messaging-integration")
	producerCtx, producer := tracer.Start(ctx, "publish order", trace.WithSpanKind(trace.SpanKindProducer))
	err := publish(producerCtx)
	producer.End()
	if err != nil {
		t.Fatal(err)
	}
	expected := make(propagation.MapCarrier)
	propagation.TraceContext{}.Inject(producerCtx, expected)

	delivered := make(chan string, 1)
	stopped := make(chan error, 1)
	consumerCtx, stop := context.WithCancel(ctx)
	defer func() {
		stop()
		if err := <-stopped; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()
	go func() {
		stopped <- consume(consumerCtx, func(ctx context.Context, header string) error {
			_, span := tracer.Start(ctx, "consume order", trace.WithSpanKind(trace.SpanKindConsumer))
			span.End()
			delivered <- header
			return nil
		})
	}()
	select {
	case header := <-delivered:
		if header != expected.Get("traceparent") {
			t.Fatalf("broker delivered traceparent %q, want %q", header, expected.Get("traceparent"))
		}
	case <-ctx.Done():
		t.Fatal("consumer did not receive the message", ctx.Err())
	}
	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("recorded %d spans", len(spans))
	}
	parent, child := spans[0], spans[1]
	if child.SpanContext().TraceID() != parent.SpanContext().TraceID() || !child.Parent().IsRemote() ||
		child.Parent().SpanID() != parent.SpanContext().SpanID() || child.SpanKind() != trace.SpanKindConsumer {
		t.Fatalf("trace=%s parent=%s remote=%v, want trace=%s parent=%s",
			child.SpanContext().TraceID(), child.Parent().SpanID(), child.Parent().IsRemote(),
			parent.SpanContext().TraceID(), parent.SpanContext().SpanID())
	}
}
