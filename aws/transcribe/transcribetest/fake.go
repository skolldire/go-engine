// Package transcribetest provides configurable doubles for transcribe tests.
package transcribetest

import (
	"context"

	"github.com/skolldire/go-engine/aws/transcribe"
)

// Transcriber delegates operations to the callbacks configured by the test.
type Transcriber struct {
	StartFunc        func(ctx context.Context, request transcribe.StartRequest) (transcribe.Job, error)
	StatusFunc       func(ctx context.Context, id transcribe.JobID) (transcribe.Job, error)
	InputBucketName  string
	OutputBucketName string
}

// Start calls the configured function.
func (f Transcriber) Start(ctx context.Context, request transcribe.StartRequest) (transcribe.Job, error) {
	return f.StartFunc(ctx, request)
}

// Status calls the configured function.
func (f Transcriber) Status(ctx context.Context, id transcribe.JobID) (transcribe.Job, error) {
	return f.StatusFunc(ctx, id)
}

// InputBucket returns the configured value.
func (f Transcriber) InputBucket() string {
	return f.InputBucketName
}

// OutputBucket returns the configured value.
func (f Transcriber) OutputBucket() string {
	return f.OutputBucketName
}
