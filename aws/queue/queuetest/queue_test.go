package queuetest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/queue/queuetest"
)

func TestRedelivery(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var port queue.Queue = queuetest.New()
	if _, err := queue.SendJSON(ctx, port, 21, nil); err != nil {
		t.Fatal(err)
	}
	retry := errors.New("retry")
	opts := queue.DefaultConsumeOptions()
	if err := queue.ConsumeJSON(ctx, port, func(_ context.Context, msg queue.Message[int]) error {
		if msg.Body != 21 || msg.ReceiveCount != 1 {
			t.Fatalf("first delivery: %+v", msg)
		}
		return retry
	}, opts); !errors.Is(err, retry) {
		t.Fatal(err)
	}
	if err := queue.ConsumeJSON(ctx, port, func(_ context.Context, msg queue.Message[int]) error {
		if msg.Body != 21 || msg.ReceiveCount != 2 {
			t.Fatalf("second delivery: %+v", msg)
		}
		stop()
		return nil
	}, opts); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
