package kafka

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	wire "github.com/segmentio/kafka-go"
)

func TestConfigValidation(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Brokers = []string{"localhost:9092"}
	cfg.Topic = "orders"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, malformed := range []Config{
		{Brokers: []string{"secret"}, Topic: "orders", Timeout: cfg.Timeout},
		{Brokers: cfg.Brokers, Topic: "orders", DLQTopic: "orders", Timeout: cfg.Timeout},
		{Brokers: cfg.Brokers, Topic: "orders", Timeout: 0},
	} {
		var field *ConfigError
		err := malformed.Validate()
		if !errors.As(err, &field) || !errors.Is(err, ErrInvalidConfig) || strings.Contains(err.Error(), "secret") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

func FuzzTopic(f *testing.F) {
	f.Add("orders")
	f.Add("../")
	f.Add("日本")
	f.Fuzz(func(t *testing.T, topic string) {
		cfg := DefaultConfig()
		cfg.Brokers = []string{"localhost:9092"}
		cfg.Topic = topic
		err := cfg.Validate()
		if err == nil && (len(topic) > 249 || strings.ContainsAny(topic, "/ \\:\n\r\x00")) {
			t.Fatalf("accepted topic %q", topic)
		}
	})
}

func TestBrokerOffsetAndReplay(t *testing.T) {
	broker := os.Getenv("L15_KAFKA_ADDR")
	if broker == "" {
		t.Skip("set L15_KAFKA_ADDR to a Kafka broker with topic creation enabled for this test account")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	transport := &wire.Transport{}
	admin := &wire.Client{Addr: wire.TCP(broker), Transport: transport}
	defer transport.CloseIdleConnections()
	name := fmt.Sprintf("l15-offset-%d", time.Now().UnixNano())
	topic := wire.TopicConfig{Topic: name, NumPartitions: 1, ReplicationFactor: 1}
	dlq := wire.TopicConfig{Topic: name + "-dlq", NumPartitions: 1, ReplicationFactor: 1}
	created, err := admin.CreateTopics(ctx, &wire.CreateTopicsRequest{Topics: []wire.TopicConfig{topic, dlq}})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{topic.Topic, dlq.Topic} {
		if err := created.Errors[name]; err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := admin.DeleteTopics(cleanup, &wire.DeleteTopicsRequest{Topics: []string{topic.Topic, dlq.Topic}}); err != nil {
			t.Logf("delete test topics: %v", err)
		}
	}()

	cfg := DefaultConfig()
	cfg.Brokers, cfg.Topic, cfg.GroupID = []string{broker}, name, name
	// A fresh broker can create the offsets topic asynchronously on first use.
	offsetRequest := &wire.OffsetFetchRequest{GroupID: name, Topics: map[string][]int{name: {0}}}
	for {
		offsets, err := admin.OffsetFetch(ctx, offsetRequest)
		if err == nil && offsets.Error == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("group coordinator did not become ready: %v", ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.Publish(ctx, Message{Value: []byte("first")}, Message{Value: []byte("fail")}, Message{Value: []byte("last")}); err != nil {
		t.Fatal(err)
	}

	fail := errors.New("record rejected")
	var seen []string
	handler := func(_ context.Context, m Message) error {
		seen = append(seen, string(m.Value))
		if string(m.Value) == "fail" {
			return fail
		}
		return nil
	}
	if err := client.Subscribe(ctx, handler); !errors.Is(err, fail) || !errors.Is(err, ErrNoDLQ) {
		t.Fatalf("subscription failure: %v", err)
	}
	if got := strings.Join(seen, ","); got != "first,fail" {
		t.Fatalf("deliveries %q", got)
	}
	offsets, err := admin.OffsetFetch(ctx, offsetRequest)
	if err != nil {
		t.Fatal(err)
	}
	partitions := offsets.Topics[name]
	if offsets.Error != nil || len(partitions) != 1 || partitions[0].Error != nil || partitions[0].CommittedOffset != 1 {
		t.Fatalf("unexpected committed offset: %+v", offsets)
	}

	// A fresh member resumes at the failed record and parks it before progressing.
	cfg.DLQTopic = dlq.Topic
	restarted, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	resume, stop := context.WithCancel(ctx)
	defer stop()
	seen = nil
	err = restarted.Subscribe(resume, func(ctx context.Context, m Message) error {
		err := handler(ctx, m)
		if string(m.Value) == "last" {
			stop()
		}
		return err
	})
	if err != nil || strings.Join(seen, ",") != "fail,last" {
		t.Fatalf("replay %v: %v", seen, err)
	}
	reader := wire.NewReader(wire.ReaderConfig{Brokers: []string{broker}, Topic: dlq.Topic})
	defer reader.Close()
	parked, err := reader.FetchMessage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	parkedMessage := fromWire(parked)
	if string(parkedMessage.Value) != "fail" || parkedMessage.Headers["x-original-offset"] != "1" {
		t.Fatalf("unexpected DLQ record: %+v", parkedMessage)
	}
}

func TestGoroutineLeaks(t *testing.T) {
	t.Cleanup(func() {
		if profile := pprof.Lookup("goroutineleak"); profile == nil || profile.Count() != 0 {
			t.Fatal("goroutineleak profile unavailable or contains leaked goroutines")
		}
	})
	cfg := DefaultConfig()
	cfg.Brokers, cfg.Topic, cfg.GroupID = []string{"localhost:9092"}, "orders", "test"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := client.Subscribe(ctx, func(context.Context, Message) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
}
