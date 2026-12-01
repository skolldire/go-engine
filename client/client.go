package client

import (
	"context"
	"errors"
	"fmt"
)

// ErrInvalidCall identifies invalid client call. Match it with errors.Is; returned errors may wrap additional private causes.
var ErrInvalidCall = errors.New("invalid client call")

// Invocation names a component and operation without carrying payloads or lifecycle state.
type Invocation struct {
	// Component supplies component for Invocation; the enclosing type defines validation and ownership.
	Component string
	// Operation supplies operation for Invocation; the enclosing type defines validation and ownership.
	Operation string
}

// Operation performs typed caller work using a cooperative context; returned values and causes remain caller-owned.
type Operation[T any] func(context.Context) (T, error)

// Handler executes a typed invocation with its operation; implementations define their own concurrency requirements.
type Handler[T any] func(context.Context, Invocation, Operation[T]) (T, error)

// Middleware wraps a handler without taking ownership of its dependencies.
type Middleware[T any] func(Handler[T]) Handler[T]

// Chain builds a reusable typed handler in middleware order. It rejects nil handlers or middleware results and does not revalidate invocations at execution.
func Chain[T any](next Handler[T], middleware ...Middleware[T]) (Handler[T], error) {
	if next == nil {
		return nil, fmt.Errorf("%w: next is nil", ErrInvalidCall)
	}
	for i := len(middleware) - 1; i >= 0; i-- {
		if middleware[i] == nil {
			return nil, fmt.Errorf("%w: middleware[%d] is nil", ErrInvalidCall, i)
		}
		next = middleware[i](next)
		if next == nil {
			return nil, fmt.Errorf("%w: middleware[%d] returned nil handler", ErrInvalidCall, i)
		}
	}
	return next, nil
}

// Do validates and executes typed caller work under the documented policy, preserving the returned value and error causes. Cancellation is cooperative and caller panics propagate.
func Do[T any](ctx context.Context, info Invocation, operation Operation[T], middleware ...Middleware[T]) (T, error) {
	var zero T
	if ctx == nil {
		return zero, fmt.Errorf("%w: ctx is nil", ErrInvalidCall)
	}
	if operation == nil {
		return zero, fmt.Errorf("%w: operation is nil", ErrInvalidCall)
	}
	if size := len(info.Component); size == 0 || size > 128 {
		return zero, fmt.Errorf("%w: Component length %d bytes; expected 1..128", ErrInvalidCall, size)
	}
	if size := len(info.Operation); size == 0 || size > 128 {
		return zero, fmt.Errorf("%w: Operation length %d bytes; expected 1..128", ErrInvalidCall, size)
	}
	chain, err := Chain(func(ctx context.Context, _ Invocation, operation Operation[T]) (T, error) {
		return operation(ctx)
	}, middleware...)
	if err != nil {
		return zero, err
	}
	return chain(ctx, info, operation)
}
