package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	// ErrStackClosed indicates that shutdown has started.
	ErrStackClosed = errors.New("engine stack is closing or closed")
	// ErrInvalidCloser indicates a missing closer or name.
	ErrInvalidCloser = errors.New("invalid engine closer")
	// ErrNilContext indicates that a caller passed a nil context to Close.
	ErrNilContext = errors.New("nil engine stack close context")
	// ErrCloserPanic indicates that a callback panicked during shutdown.
	ErrCloserPanic = errors.New("engine closer panicked")
)

type closerEntry struct {
	name  string
	close func(context.Context) error
}

// Stack releases callbacks in reverse registration order. Its zero value is
// ready to use. A Stack is safe for concurrent use and must not be copied.
type Stack struct {
	mu       sync.Mutex
	entries  []closerEntry
	done     chan struct{}
	closeErr error
}

// Defer takes ownership of a closer on success. On error, the caller retains
// ownership. Names identify errors and may repeat.
func (s *Stack) Defer(name string, close func(context.Context) error) error {
	if strings.TrimSpace(name) == "" || close == nil {
		return ErrInvalidCloser
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done != nil {
		return ErrStackClosed
	}
	s.entries = append(s.entries, closerEntry{name: name, close: close})
	return nil
}

// Close runs the callbacks once, in LIFO order, and joins their named errors.
// The first caller's context bounds the callbacks cooperatively. Concurrent
// callers can wait for the same result or cancel their own wait. A callback
// must return before another callback is started.
func (s *Stack) Close(ctx context.Context) (err error) {
	if ctx == nil {
		return ErrNilContext
	}

	s.mu.Lock()
	if s.done != nil {
		done := s.done
		s.mu.Unlock()
		select {
		case <-done:
			return s.closeErr
		default:
		}
		select {
		case <-done:
			return s.closeErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	s.done = make(chan struct{})
	entries := s.entries
	s.entries = nil
	s.mu.Unlock()
	defer func() {
		s.closeErr = err
		close(s.done)
	}()

	failures := make([]error, 0)
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		if err := callCloser(ctx, entry.close); err != nil {
			failures = append(failures, fmt.Errorf("closing %s: %w", entry.name, err))
		}
	}
	return errors.Join(failures...)
}

func callCloser(ctx context.Context, close func(context.Context) error) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrCloserPanic
		}
	}()
	return close(ctx)
}
