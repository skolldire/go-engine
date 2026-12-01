package rabbitmq

import (
	"context"
	"errors"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

type testAck struct {
	acks    int
	nacks   int
	requeue bool
	err     error
}

func (a *testAck) Ack(_ uint64, multiple bool) error {
	if multiple {
		panic("multiple acknowledgement")
	}
	a.acks++
	return a.err
}

func (a *testAck) Nack(_ uint64, multiple, requeue bool) error {
	if multiple {
		panic("multiple rejection")
	}
	a.nacks++
	a.requeue = requeue
	return a.err
}

func (a *testAck) Reject(_ uint64, _ bool) error { panic("unexpected reject") }

func TestDeliveryDisposition(t *testing.T) {
	handlerErr := errors.New("failed")
	for _, tt := range []struct {
		name        string
		handler     Handler
		requeue     bool
		want        error
		acks, nacks int
	}{
		{"success", func(context.Context, Delivery) error { return nil }, false, nil, 1, 0},
		{"DLX", func(context.Context, Delivery) error { return handlerErr }, false, handlerErr, 0, 1},
		{"requeue", func(context.Context, Delivery) error { return handlerErr }, true, handlerErr, 0, 1},
		{"panic", func(context.Context, Delivery) error { panic("secret") }, false, ErrHandlerPanic, 0, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ack := &testAck{}
			outcome, err := settle(t.Context(), amqp.Delivery{Acknowledger: ack}, tt.handler, tt.requeue, disposition)
			if err != nil || !errors.Is(outcome, tt.want) || ack.acks != tt.acks || ack.nacks != tt.nacks || ack.requeue != tt.requeue {
				t.Fatalf("outcome=%v err=%v ack=%+v", outcome, err, ack)
			}
		})
	}
}

func TestCanceledHandlerLeavesDeliveryUnsettled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ack := &testAck{}
	outcome, err := settle(ctx, amqp.Delivery{Acknowledger: ack}, func(context.Context, Delivery) error {
		cancel()
		return nil
	}, false, disposition)
	if outcome != nil || !errors.Is(err, context.Canceled) || ack.acks != 0 || ack.nacks != 0 {
		t.Fatalf("outcome=%v err=%v ack=%+v", outcome, err, ack)
	}
}
