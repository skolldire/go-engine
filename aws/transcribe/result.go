package transcribe

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrJobFailed indicates that Transcribe ended the job unsuccessfully.
	ErrJobFailed = errors.New("transcription job failed")
	// ErrJobPending indicates that no transcript is ready.
	ErrJobPending = errors.New("transcription job is pending")
)

// WaitOptions bounds polling independently of the lifetime of the AWS job.
type WaitOptions struct{ Interval, Timeout time.Duration }

// DefaultWaitOptions polls every second for up to one minute.
func DefaultWaitOptions() WaitOptions {
	return WaitOptions{Interval: time.Second, Timeout: time.Minute}
}

// Wait returns the terminal job state. Cancelling the context stops local polling.
func (c *Client) Wait(ctx context.Context, id JobID, opts WaitOptions) (Job, error) {
	if ctx == nil || opts.Interval <= 0 || opts.Timeout <= 0 {
		return Job{}, &ConfigError{Field: "wait", Reason: "requires a context, positive interval and timeout"}
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()
	for {
		job, err := c.Status(ctx, id)
		if err != nil {
			return Job{}, err
		}
		switch job.State {
		case Completed:
			return job, nil
		case Failed:
			return job, ErrJobFailed
		}
		timer := time.NewTimer(opts.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return Job{}, ctx.Err()
		case <-timer.C:
		}
	}
}

// Result reads the configured output object through a caller-supplied S3 reader.
// It verifies that the document belongs to the requested job.
func (c *Client) Result(ctx context.Context, id JobID, get func(context.Context, string) ([]byte, error)) (Transcript, error) {
	if ctx == nil || get == nil {
		return Transcript{}, &ConfigError{Field: "result", Reason: "requires a context and output object reader"}
	}
	job, err := c.Status(ctx, id)
	if err != nil {
		return Transcript{}, err
	}
	if job.State == Failed {
		return Transcript{}, ErrJobFailed
	}
	if job.State != Completed {
		return Transcript{}, ErrJobPending
	}
	body, err := get(ctx, job.OutputKey)
	if err != nil {
		return Transcript{}, err
	}
	result, err := DecodeTranscript(body)
	if err != nil {
		return Transcript{}, err
	}
	if result.ID != id {
		return Transcript{}, errors.New("transcription result has a different job ID")
	}
	return result, nil
}
