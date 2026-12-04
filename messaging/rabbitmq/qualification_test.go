package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestValidationAndClosedClient(t *testing.T) {
	cfg := DefaultConfig()
	cfg.URL = "amqp://localhost"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.Ping(t.Context()); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	cfg.URL = "https://secret:secret@localhost"
	var field *ConfigError
	err = cfg.Validate()
	if !errors.As(err, &field) || !errors.Is(err, ErrInvalidConfig) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func FuzzURL(f *testing.F) {
	f.Add("amqp://localhost")
	f.Add("amqps://guest:%21@localhost/%2f")
	f.Add("https://invalid")
	f.Fuzz(func(t *testing.T, address string) {
		cfg := DefaultConfig()
		cfg.URL = address
		err := cfg.Validate()
		if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestRabbitMQBrokerConfirmsAndDeadLetter(t *testing.T) {
	address := os.Getenv("GO_ENGINE_TEST_RABBITMQ_URL")
	if address == "" {
		t.Skip("set GO_ENGINE_TEST_RABBITMQ_URL to a RabbitMQ broker with queue declaration permissions")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cfg := DefaultConfig()
	cfg.URL = address
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("l15-%d", time.Now().UnixNano())
	dlq := name + "-dlq"
	if err := client.WithChannel(ctx, func(ch *amqp.Channel) error {
		if _, err := ch.QueueDeclare(dlq, false, false, false, false, nil); err != nil {
			return err
		}
		_, err := ch.QueueDeclare(name, false, false, false, false, amqp.Table{
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": dlq,
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := client.WithChannel(cleanup, func(ch *amqp.Channel) error {
			_, sourceErr := ch.QueueDelete(name, false, false, false)
			_, dlqErr := ch.QueueDelete(dlq, false, false, false)
			return errors.Join(sourceErr, dlqErr)
		}); err != nil {
			t.Logf("delete test queues: %v", err)
		}
	}()
	if err := client.Publish(ctx, Message{RoutingKey: name + "-missing", Body: []byte("unroutable")}); !errors.Is(err, ErrUnroutable) || !errors.Is(err, ErrPublishFailed) {
		t.Fatalf("unroutable result: %v", err)
	}
	msg := Message{RoutingKey: name, Body: []byte("order"), ID: "order-1"}
	if err := client.Publish(ctx, msg); err != nil {
		t.Fatal(err)
	}
	err = client.Consume(ctx, name, DeadLetter, func(_ context.Context, d Delivery) error {
		if d.ID != msg.ID {
			return fmt.Errorf("unexpected ID %q", d.ID)
		}
		panic("handler failure")
	})
	if !errors.Is(err, ErrHandlerPanic) {
		t.Fatal(err)
	}
	for {
		var found bool
		if err := client.WithChannel(ctx, func(ch *amqp.Channel) error {
			d, ok, err := ch.Get(dlq, false)
			found = ok
			if err != nil || !ok {
				return err
			}
			if d.MessageId != msg.ID || string(d.Body) != string(msg.Body) {
				return errors.New("invalid dead letter")
			}
			return d.Ack(false)
		}); err != nil {
			t.Fatal(err)
		}
		if found {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestGoroutineLeaks(t *testing.T) {
	cfg := DefaultConfig()
	cfg.URL = "amqp://localhost"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := client.Consume(ctx, "orders", Requeue, func(context.Context, Delivery) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if profile := pprof.Lookup("goroutineleak"); profile == nil || profile.Count() != 0 {
		t.Fatal("goroutineleak profile unavailable or contains leaked goroutines")
	}
}
