// Package functiontest invokes registered handlers in memory.
package functiontest

import (
	"context"
	"maps"

	"github.com/skolldire/go-engine/aws/core"
)

// Handler handles a function invocation for a test.
type Handler func(context.Context, []byte) ([]byte, error)

// Invoker implements function invocation with an immutable handler map.
type Invoker struct{ handlers map[string]Handler }

// New returns an invoker for the supplied functions.
func New(handlers map[string]Handler) *Invoker { return &Invoker{handlers: maps.Clone(handlers)} }

// Invoke runs the registered handler in the caller's goroutine.
func (i *Invoker) Invoke(ctx context.Context, name string, body []byte) ([]byte, error) {
	if ctx == nil {
		return nil, core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	handler := i.handlers[name]
	if handler == nil {
		return nil, core.ErrNotFound
	}
	return handler(ctx, body)
}
