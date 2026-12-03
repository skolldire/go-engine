package kinesis

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/aws/aws-sdk-go-v2/service/kinesis/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestKinesisContextPropagation(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Kinesis")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Name = fmt.Sprintf("go-engine-trace-%d", time.Now().UnixNano())
	type traceKey struct{}
	const traceparent = "00-12345678901234567890123456789012-1234567890123456-01"
	producer, err := NewWithDependencies(session, cfg, Dependencies{
		InjectHeaders: func(ctx context.Context, headers map[string]string) map[string]string {
			if parent, ok := ctx.Value(traceKey{}).(string); ok {
				headers["traceparent"] = parent
			}
			return headers
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	consumer, err := NewWithDependencies(session, cfg, Dependencies{
		ExtractHeaders: func(ctx context.Context, headers map[string]string) context.Context {
			return context.WithValue(ctx, traceKey{}, headers["traceparent"])
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	native := producer.Raw()
	input := &sdk.CreateStreamInput{StreamName: &cfg.Name, ShardCount: aws.Int32(1),
		StreamModeDetails: &types.StreamModeDetails{StreamMode: types.StreamModeProvisioned}}
	if _, err := native.CreateStream(ctx, input); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := native.DeleteStream(cleanup, &sdk.DeleteStreamInput{StreamName: &cfg.Name}); err != nil {
			t.Error(err)
		}
	})
	waiter := sdk.NewStreamExistsWaiter(native, func(opts *sdk.StreamExistsWaiterOptions) {
		opts.MinDelay, opts.MaxDelay = 100*time.Millisecond, time.Second
	})
	if err := waiter.Wait(ctx, &sdk.DescribeStreamInput{StreamName: &cfg.Name}, 20*time.Second); err != nil {
		t.Fatal(err)
	}

	type order struct{ Quantity int }
	position, err := PublishJSON(context.WithValue(ctx, traceKey{}, traceparent), producer, "42", order{3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PublishJSON(ctx, producer, "42", order{4}, position); err != nil {
		t.Fatal(err)
	}
	received := 0
	err = Consume(ctx, consumer, nil, func(handlerCtx context.Context, record Record[order]) error {
		received++
		if record.Key != "42" || record.Value.Quantity != received+2 {
			t.Fatalf("record %d = %+v", received, record)
		}
		trace := handlerCtx.Value(traceKey{})
		if (received == 1 && trace != traceparent) || (received == 2 && trace != nil) {
			t.Fatalf("record %d traceparent = %v", received, trace)
		}
		if received == 2 {
			cancel()
		}
		return nil
	})
	if err != context.Canceled || received != 2 {
		t.Fatalf("received %d records, err = %v", received, err)
	}
}
