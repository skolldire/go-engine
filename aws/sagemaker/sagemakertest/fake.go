// Package sagemakertest provides configurable doubles for sagemaker tests.
package sagemakertest

import (
	"context"
)

// Predictor adapts a test function to the application port.
type Predictor[Input, Output any] func(ctx context.Context, input Input) (Output, error)

// InvokeJSON calls the configured function.
func (f Predictor[Input, Output]) InvokeJSON(ctx context.Context, input Input) (Output, error) {
	return f(ctx, input)
}
