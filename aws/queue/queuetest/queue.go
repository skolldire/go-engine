// Package queuetest contains an in-memory implementation of the queue port.
package queuetest

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/queue"
)

// Queue stores opaque message deliveries for unit tests. Construct it with New.
type Queue struct {
	mu      sync.Mutex
	pending []queue.Message[[]byte]
	next    uint64
	wakeup  chan struct{}
}

// New constructs an empty fake.
func New() *Queue { return &Queue{wakeup: make(chan struct{}, 1)} }

// Send enqueues a copy of the message.
func (q *Queue) Send(ctx context.Context, body []byte, attributes map[string]string) (string, error) {
	if ctx == nil || len(body) == 0 {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.next++
	id := fmt.Sprint(q.next)
	q.pending = append(q.pending, queue.Message[[]byte]{ID: id, Body: slices.Clone(body), Attributes: maps.Clone(attributes)})
	q.notify()
	return id, nil
}

func (q *Queue) notify() {
	select {
	case q.wakeup <- struct{}{}:
	default:
	}
}

func (q *Queue) take() (queue.Message[[]byte], bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.pending) == 0 {
		return queue.Message[[]byte]{}, false
	}
	msg := q.pending[0]
	q.pending[0] = queue.Message[[]byte]{}
	q.pending = q.pending[1:]
	if len(q.pending) != 0 {
		q.notify()
	}
	msg.ReceiveCount++
	return msg, true
}

// Consume runs serially for deterministic tests. A failed delivery is retained
// and processing returns the handler error so the test can explicitly retry it.
func (q *Queue) Consume(ctx context.Context, handler func(context.Context, queue.Message[[]byte]) error, opts queue.ConsumeOptions) error {
	if ctx == nil || handler == nil {
		return core.ErrInvalidInput
	}
	for ctx.Err() == nil {
		msg, ok := q.take()
		if !ok {
			select {
			case <-ctx.Done():
				return context.Cause(ctx)
			case <-q.wakeup:
				continue
			}
		}
		copy := msg
		copy.Body = slices.Clone(msg.Body)
		copy.Attributes = maps.Clone(msg.Attributes)
		if err := handler(ctx, copy); err != nil {
			q.mu.Lock()
			q.pending = append(q.pending, msg)
			q.notify()
			q.mu.Unlock()
			if opts.OnHandlerError != nil {
				opts.OnHandlerError(err)
			}
			return err
		}
	}
	return context.Cause(ctx)
}

// SendBatch validates the entries and stores them in input order.
func (q *Queue) SendBatch(ctx context.Context, messages []queue.Outgoing) ([]queue.BatchResult, error) {
	if ctx == nil || len(messages) == 0 {
		return nil, core.ErrInvalidInput
	}
	for _, message := range messages {
		if len(message.Body) == 0 {
			return nil, core.ErrInvalidInput
		}
	}
	results := make([]queue.BatchResult, len(messages))
	for i, message := range messages {
		id, err := q.Send(ctx, message.Body, message.Attributes)
		results[i] = queue.BatchResult{ID: id, Err: err}
		if err != nil {
			return results, err
		}
	}
	return results, nil
}
