// Package appconfigtest provides configurable doubles for appconfig tests.
package appconfigtest

import (
	"context"
)

// Config delegates operations to the callbacks configured by the test.
type Config[T any] struct {
	CurrentFunc   func() (T, error)
	LastErrorFunc func() error
	RunFunc       func(ctx context.Context) error
}

// Current calls the configured function.
func (f Config[T]) Current() (T, error) {
	return f.CurrentFunc()
}

// LastError calls the configured function.
func (f Config[T]) LastError() error {
	return f.LastErrorFunc()
}

// Run calls the configured function.
func (f Config[T]) Run(ctx context.Context) error {
	return f.RunFunc(ctx)
}
