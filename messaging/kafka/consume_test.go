package kafka

import (
	"context"
	"errors"
	"reflect"
	"testing"

	wire "github.com/segmentio/kafka-go"
)

func TestPartitionStopsBeforeLaterOffset(t *testing.T) {
	handlerErr := errors.New("handler failed")
	dlqErr := errors.New("DLQ write failed")
	for _, tt := range []struct {
		name      string
		park      func(context.Context, wire.Message) error
		want      error
		committed []int64
	}{
		{"no DLQ", nil, ErrNoDLQ, []int64{6}},
		{"failed DLQ", func(context.Context, wire.Message) error { return dlqErr }, dlqErr, []int64{6}},
		{"acknowledged DLQ", func(context.Context, wire.Message) error { return nil }, context.Canceled, []int64{6, 9, 10}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			offsets := []int64{5, 8, 9}
			fetched := 0
			var committed []int64
			err := consumePartition(t.Context(), func(context.Context) (wire.Message, error) {
				if fetched == len(offsets) {
					return wire.Message{}, context.Canceled
				}
				m := wire.Message{Offset: offsets[fetched]}
				fetched++
				return m, nil
			}, func(_ context.Context, m Message) error {
				if m.Offset == 8 {
					return handlerErr
				}
				return nil
			}, tt.park, func(_ context.Context, m wire.Message) error {
				committed = append(committed, m.Offset+1)
				return nil
			})
			if !errors.Is(err, tt.want) || !reflect.DeepEqual(committed, tt.committed) {
				t.Fatalf("err=%v committed=%v, want %v and %v", err, committed, tt.want, tt.committed)
			}
			if tt.want != context.Canceled && (fetched != 2 || !errors.Is(err, handlerErr)) {
				t.Fatalf("fetched=%d err=%v", fetched, err)
			}
		})
	}
}

func TestPartitionCancellationPreventsCommit(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := consumePartition(ctx, func(context.Context) (wire.Message, error) {
		return wire.Message{}, nil
	}, func(context.Context, Message) error {
		cancel()
		return nil
	}, nil, func(context.Context, wire.Message) error {
		t.Fatal("committed after cancellation")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPartitionStopsAfterCommitError(t *testing.T) {
	rejected := errors.New("commit refused")
	fetches := 0
	err := consumePartition(t.Context(), func(context.Context) (wire.Message, error) {
		fetches++
		return wire.Message{Offset: int64(fetches)}, nil
	}, func(context.Context, Message) error { return nil }, nil, func(context.Context, wire.Message) error {
		return rejected
	})
	if !errors.Is(err, rejected) || fetches != 1 {
		t.Fatalf("fetches=%d err=%v", fetches, err)
	}
}
