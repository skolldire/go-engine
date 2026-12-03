package rabbitmq

import (
	"context"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// FailurePolicy selects the disposition RabbitMQ receives for handler failures.
type FailurePolicy uint8

const (
	// Requeue rejects a delivery and asks RabbitMQ to redeliver it.
	Requeue FailurePolicy = iota
	// DeadLetter rejects without requeueing. Configure a dead-letter exchange
	// on the queue before using this policy.
	DeadLetter
)

// Delivery is a record delivered to a handler. The consumer owns its acknowledgement.
type Delivery struct {
	Exchange, RoutingKey string
	Body                 []byte
	Headers              map[string]any
	ContentType, ID      string
	Redelivered          bool
}

// Handler returns nil only when the delivery can be acknowledged.
type Handler func(context.Context, Delivery) error

// Consume blocks while reading the queue. Each delivery is acknowledged after
// success, or rejected according to policy before the handler error is returned.
func (c *Client) Consume(ctx context.Context, queue string, policy FailurePolicy, handler Handler) error {
	if ctx == nil || queue == "" || handler == nil || (policy != Requeue && policy != DeadLetter) {
		return ErrInvalidInput
	}
	if ctx.Err() != nil {
		return nil
	}
	select {
	case <-c.done:
		return ErrClosed
	default:
	}

	if c.deps.ExtractHeaders != nil {
		next := handler
		handler = func(ctx context.Context, delivery Delivery) error {
			return next(c.deps.ExtractHeaders(ctx, delivery.Headers), delivery)
		}
	}
	setup, cancel := context.WithTimeout(ctx, c.config.Timeout)
	s, err := c.dial(setup)
	if err != nil {
		cancel()
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	defer func() { _ = s.close(c.config.Timeout) }()
	deliveries, err := c.subscribe(setup, s, queue)
	cancel()
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return errors.Join(ErrConnection, err)
	}
	acknowledge := func(d amqp.Delivery, outcome error, requeue bool) error {
		ackCtx, stop := context.WithTimeout(ctx, c.config.Timeout)
		defer stop()
		restore, err := setDeadline(ackCtx, s.socket)
		if err != nil {
			return err
		}
		defer restore()
		return disposition(d, outcome, requeue)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if ctx.Err() != nil {
				return nil
			}
			if !ok {
				return ErrConnection
			}
			outcome, ackErr := settle(ctx, d, handler, policy == Requeue, acknowledge)
			if ackErr != nil {
				if ctx.Err() != nil {
					return nil
				}
				return errors.Join(outcome, fmt.Errorf("settle delivery: %w", ackErr))
			}
			if outcome != nil {
				return outcome
			}
		}
	}
}

func (c *Client) subscribe(ctx context.Context, s *session, queue string) (<-chan amqp.Delivery, error) {
	restore, err := setDeadline(ctx, s.socket)
	if err != nil {
		return nil, err
	}
	defer restore()
	ch, err := s.conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Qos(c.config.Prefetch, 0, false); err != nil {
		return nil, err
	}
	return ch.Consume(queue, "", false, false, false, false, nil)
}

func settle(ctx context.Context, d amqp.Delivery, handler Handler, requeue bool, acknowledge func(amqp.Delivery, error, bool) error) (error, error) {
	outcome := callHandler(ctx, d, handler)
	if err := ctx.Err(); err != nil {
		return outcome, err
	}
	return outcome, acknowledge(d, outcome, requeue)
}

func callHandler(ctx context.Context, d amqp.Delivery, handler Handler) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrHandlerPanic
		}
	}()
	return handler(ctx, Delivery{
		Exchange: d.Exchange, RoutingKey: d.RoutingKey, Body: d.Body, Headers: d.Headers,
		ContentType: d.ContentType, ID: d.MessageId, Redelivered: d.Redelivered,
	})
}

func disposition(d amqp.Delivery, outcome error, requeue bool) error {
	if outcome != nil {
		return d.Nack(false, requeue)
	}
	return d.Ack(false)
}
