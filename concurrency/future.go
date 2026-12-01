package concurrency

import (
	"context"
	"sync"
	"time"
)

// Job supplies one typed input with its admission identity and weight.
type Job[I any] struct {
	// ID identifies the job or verified token according to its enclosing type.
	ID string
	// Key identifies the per-key scheduling lane.
	Key string
	// Weight accounts for weighted admission.
	Weight int64
	// Value holds the caller value; PanicError values are private diagnostics.
	Value I
}

// Task executes typed caller work with a cooperative context; worker panic containment follows the module contract.
type Task[I, O any] func(context.Context, I) (O, error)

// Result contains a value and its associated outcome without implying durable delivery.
type Result[O any] struct {
	// ID identifies the job or verified token according to its enclosing type.
	ID string
	// Key identifies the per-key scheduling lane.
	Key string
	// Sequence records sequence in this independent result snapshot.
	Sequence uint64
	// Value holds the caller value; PanicError values are private diagnostics.
	Value O
	// Err identifies . Match it with errors.Is; returned errors may wrap additional private causes.
	Err error
	// State records state in this independent result snapshot.
	State State
	// AcceptedAt records accepted at in this independent result snapshot.
	AcceptedAt time.Time
	// StartedAt records started at in this independent result snapshot.
	StartedAt time.Time
	// FinishedAt records finished at in this independent result snapshot.
	FinishedAt time.Time
}

// Future tracks one submitted result. Waiting may be canceled without forcibly terminating the task.
type Future[O any] struct {
	mu     sync.Mutex
	done   chan struct{}
	result Result[O]
	cancel func(error)
}

// Done returns a channel closed when the result becomes terminal.
func (f *Future[O]) Done() <-chan struct{} {
	if f == nil {
		return nil
	}
	return f.done
}

// Wait waits for the terminal task result or for ctx cancellation. Canceling
// this wait does not forcibly stop the underlying task; Result.Err is the task
// outcome, while the returned error reports a failed wait.
func (f *Future[O]) Wait(ctx context.Context) (Result[O], error) {
	var zero Result[O]
	if f == nil || f.done == nil || ctx == nil {
		return zero, invalid("future", "requires initialized future and non-nil context")
	}
	select {
	case <-f.done:
		return f.result, nil
	default:
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-f.done:
		return f.result, nil
	}
}

// Cancel requests cancellation without forcibly stopping a running caller task.
func (f *Future[O]) Cancel(cause error) {
	if f == nil {
		return
	}
	if cause == nil {
		cause = context.Canceled
	}
	f.mu.Lock()
	cancel := f.cancel
	f.mu.Unlock()
	if cancel != nil {
		cancel(cause)
	}
}
