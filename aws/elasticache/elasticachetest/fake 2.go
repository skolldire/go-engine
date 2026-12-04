// Package elasticachetest provides configurable doubles for elasticache tests.
package elasticachetest

import (
	"context"
)

// Signer adapts a test function to the application port.
type Signer func(ctx context.Context) (string, error)

// Token calls the configured function.
func (f Signer) Token(ctx context.Context) (string, error) {
	return f(ctx)
}
