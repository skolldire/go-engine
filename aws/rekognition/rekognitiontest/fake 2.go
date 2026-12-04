// Package rekognitiontest provides configurable doubles for rekognition tests.
package rekognitiontest

import (
	"context"

	"github.com/skolldire/go-engine/aws/rekognition"
)

// Detector delegates operations to the callbacks configured by the test.
type Detector struct {
	DetectLabelsFunc func(ctx context.Context, key string) ([]rekognition.Label, error)
	BucketName       string
}

// DetectLabels calls the configured function.
func (f Detector) DetectLabels(ctx context.Context, key string) ([]rekognition.Label, error) {
	return f.DetectLabelsFunc(ctx, key)
}

// Bucket returns the configured value.
func (f Detector) Bucket() string {
	return f.BucketName
}
