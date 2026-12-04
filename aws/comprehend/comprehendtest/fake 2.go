// Package comprehendtest provides configurable doubles for comprehend tests.
package comprehendtest

import (
	"context"

	"github.com/skolldire/go-engine/aws/comprehend"
)

// Detector adapts a test function to the application port.
type Detector func(ctx context.Context, text string) (comprehend.Result, error)

// DetectSentiment calls the configured function.
func (f Detector) DetectSentiment(ctx context.Context, text string) (comprehend.Result, error) {
	return f(ctx, text)
}
