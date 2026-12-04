package queue

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/aws/smithy-go"
	"github.com/skolldire/go-engine/aws/core"
)

func retryDelay(count int, base, maximum time.Duration) time.Duration {
	delay := base
	for i := 1; i < count && delay < maximum; i++ {
		delay = min(delay*2, maximum)
	}
	upper := int64(delay / time.Second)
	lower := max(1, upper/2)
	offset, err := rand.Int(rand.Reader, big.NewInt(upper-lower+1))
	if err != nil {
		return delay
	}
	return time.Duration(lower+offset.Int64()) * time.Second
}

func (c *Client) extendBatch(ctx context.Context, url string, active map[int]delivery, opts ConsumeOptions) {
	visibility := opts.Visibility
	if len(active) == 0 {
		return
	}
	entries := make([]types.ChangeMessageVisibilityBatchRequestEntry, 0, len(active))
	for i, item := range active {
		entries = append(entries, types.ChangeMessageVisibilityBatchRequestEntry{Id: aws.String(strconv.Itoa(i)), ReceiptHandle: item.message.ReceiptHandle, VisibilityTimeout: seconds32(visibility)})
	}
	var output *sqs.ChangeMessageVisibilityBatchOutput
	callCtx, cancel := context.WithTimeout(ctx, visibility/2)
	defer cancel()
	err := retryTransport(callCtx, opts.TransportAttempts, func() error {
		return c.call(callCtx, "extend message visibility batch", func(ctx context.Context) error {
			var err error
			output, err = c.sdk.ChangeMessageVisibilityBatch(ctx, &sqs.ChangeMessageVisibilityBatchInput{QueueUrl: aws.String(url), Entries: entries})
			return err
		})
	})
	if ctx.Err() != nil {
		return
	}
	results := make(map[string]error, len(entries))
	if err == nil {
		for _, entry := range output.Successful {
			results[aws.ToString(entry.Id)] = nil
		}
		for _, entry := range output.Failed {
			results[aws.ToString(entry.Id)] = batchEntryError(entry)
		}
	}
	for i, item := range active {
		failure := err
		if failure == nil {
			var ok bool
			failure, ok = results[strconv.Itoa(i)]
			if !ok {
				failure = errors.New("SQS visibility response omitted an entry")
			}
		}
		if failure != nil {
			item.cancel(failure)
			delete(active, i)
		}
	}
}

func batchEntryError(entry types.BatchResultErrorEntry) error {
	return fmt.Errorf("SQS batch entry %s: %s", aws.ToString(entry.Id), aws.ToString(entry.Code))
}

func (c *Client) flushAcks(ctx context.Context, url string, in <-chan delivery, opts ConsumeOptions, take func([]delivery) []types.Message) error {
	var failures error
	var shutdownDeadline time.Time
	budget := min(c.timeout, 5*time.Second)
	for first := range in {
		entries := []delivery{first}
		timer := time.NewTimer(opts.AckWindow)
	collect:
		for len(entries) < 10 {
			select {
			case msg, ok := <-in:
				if !ok {
					break collect
				}
				entries = append(entries, msg)
			case <-timer.C:
				break collect
			case <-ctx.Done():
				break collect
			}
		}
		timer.Stop()
		now := time.Now()
		deadline := now.Add(budget)
		stopping := ctx.Err() != nil
		if stopping {
			if shutdownDeadline.IsZero() {
				shutdownDeadline = deadline
			}
			deadline = shutdownDeadline
		}
		ackCtx, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
		err := c.deleteBatch(ackCtx, url, take(entries), opts.TransportAttempts)
		cancel()
		if !stopping && ctx.Err() != nil {
			shutdownDeadline = deadline
		}
		if err != nil {
			failures = errors.Join(failures, err)
			if opts.OnHandlerError != nil {
				opts.OnHandlerError(err)
			}
		}
	}
	return failures
}

func (c *Client) deleteBatch(ctx context.Context, url string, messages []types.Message, maxAttempts int) error {
	entries := make([]types.DeleteMessageBatchRequestEntry, len(messages))
	for i, msg := range messages {
		entries[i] = types.DeleteMessageBatchRequestEntry{Id: aws.String(strconv.Itoa(i)), ReceiptHandle: msg.ReceiptHandle}
	}
	var failures error
	for attempt := 0; len(entries) > 0; attempt++ {
		var output *sqs.DeleteMessageBatchOutput
		err := c.call(ctx, "acknowledge message batch", func(ctx context.Context) error {
			var err error
			output, err = c.sdk.DeleteMessageBatch(ctx, &sqs.DeleteMessageBatchInput{QueueUrl: aws.String(url), Entries: entries})
			return err
		})
		if err != nil {
			if !retryAcknowledgement(err) {
				return errors.Join(failures, err)
			}
		} else {
			results := make(map[string]bool, len(entries))
			for _, entry := range output.Successful {
				results[aws.ToString(entry.Id)] = false
			}
			for _, entry := range output.Failed {
				results[aws.ToString(entry.Id)] = !entry.SenderFault
				if entry.SenderFault {
					failures = errors.Join(failures, batchEntryError(entry))
				}
			}
			pending := entries[:0]
			for _, entry := range entries {
				retry, ok := results[aws.ToString(entry.Id)]
				if retry || !ok {
					pending = append(pending, entry)
				}
			}
			entries = pending
		}
		if len(entries) > 0 {
			if maxAttempts > 0 && attempt+1 >= maxAttempts {
				return errors.Join(failures, fmt.Errorf("SQS acknowledgement left %d entries pending after %d attempts", len(entries), maxAttempts), err)
			}
			timer := time.NewTimer(time.Duration(1<<min(attempt, 4)) * 25 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return errors.Join(failures, fmt.Errorf("SQS acknowledgement left %d entries pending: %w", len(entries), ctx.Err()))
			case <-timer.C:
			}
		}
	}
	return failures
}

func retryAcknowledgement(err error) bool {
	var apiErr smithy.APIError
	var networkErr net.Error
	return errors.Is(err, core.ErrThrottled) || errors.Is(err, core.ErrTimeout) ||
		errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkErr) ||
		errors.As(err, &apiErr) && apiErr.ErrorFault() == smithy.FaultServer
}

func retryTransport(ctx context.Context, attempts int, call func() error) error {
	for i := 1; ; i++ {
		err := call()
		if err == nil || i >= attempts || !retryAcknowledgement(err) {
			return err
		}
		timer := time.NewTimer(time.Duration(1<<min(i-1, 4)) * 25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return errors.Join(err, ctx.Err())
		case <-timer.C:
		}
	}
}
