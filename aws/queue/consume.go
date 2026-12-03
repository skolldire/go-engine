package queue

import (
	"context"
	"errors"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// ConsumeOptions controls worker concurrency, long polling and visibility.
type ConsumeOptions struct {
	Workers    int
	Poll       time.Duration
	Visibility time.Duration
	// OnHandlerError optionally observes individual failures. It must be concurrency-safe.
	OnHandlerError func(error)
}

// DefaultConsumeOptions starts one worker with bounded polling and visibility.
func DefaultConsumeOptions() ConsumeOptions {
	return ConsumeOptions{Workers: 1, Poll: 10 * time.Second, Visibility: 30 * time.Second}
}

func (o ConsumeOptions) validate(timeout time.Duration) error {
	switch {
	case o.Workers < 1 || o.Workers > 64:
		return &ConfigError{"Workers", "must be between 1 and 64"}
	case o.Poll < time.Second || o.Poll > 20*time.Second || o.Poll%time.Second != 0 || o.Poll >= timeout:
		return &ConfigError{"Poll", "must be a whole second between 1 and 20 and below the session timeout"}
	case o.Visibility < 2*time.Second || o.Visibility > 12*time.Hour || o.Visibility%time.Second != 0:
		return &ConfigError{"Visibility", "must be a whole second between 2 seconds and 12 hours"}
	}
	return nil
}

// Consume polls until ctx ends or a transport call fails.
func (c *Client) Consume(ctx context.Context, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions) error {
	if ctx == nil || handler == nil {
		return &ConfigError{"Consume", "context and handler are required"}
	}
	if err := opts.validate(c.timeout); err != nil {
		return err
	}
	ctx, finish := context.WithCancelCause(ctx)
	defer finish(nil)
	url, err := c.queueURL(ctx)
	if err != nil {
		return err
	}
	var workers sync.WaitGroup
	for range opts.Workers {
		workers.Go(func() {
			for ctx.Err() == nil {
				if err := c.consumeOne(ctx, url, handler, opts); err != nil {
					c.forget(url, err)
					finish(err)
				}
			}
		})
	}
	workers.Wait()
	return context.Cause(ctx)
}

func (c *Client) consumeOne(ctx context.Context, url string, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions) error {
	if c.deps.Admission != nil {
		release, err := c.deps.Admission.Acquire(ctx, 1)
		if err != nil {
			return err
		}
		if release == nil {
			return &ConfigError{"Admission", "successful acquire must return a release function"}
		}
		defer release()
	}
	var messages []types.Message
	err := c.call(ctx, "receive messages", func(ctx context.Context) error {
		out, err := c.sdk.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl: aws.String(url), MaxNumberOfMessages: 1,
			WaitTimeSeconds: seconds32(opts.Poll), VisibilityTimeout: seconds32(opts.Visibility),
			MessageAttributeNames:       []string{"All"},
			MessageSystemAttributeNames: []types.MessageSystemAttributeName{types.MessageSystemAttributeNameApproximateReceiveCount},
		})
		if err == nil {
			messages = out.Messages
		}
		return err
	})
	if err != nil || len(messages) == 0 {
		return err
	}
	msg := messages[0]
	handlerErr, visibilityErr := c.handle(ctx, url, msg, handler, opts)
	if visibilityErr != nil {
		return visibilityErr
	}
	if handlerErr != nil {
		if opts.OnHandlerError != nil {
			opts.OnHandlerError(handlerErr)
		}
		return nil
	}
	// A finished handler still deserves a bounded acknowledgement during shutdown.
	ackCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), min(c.timeout, 5*time.Second))
	defer stop()
	return c.call(ackCtx, "acknowledge message", func(ctx context.Context) error {
		_, err := c.sdk.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: aws.String(url), ReceiptHandle: msg.ReceiptHandle})
		return err
	})
}

func (c *Client) handle(ctx context.Context, url string, msg types.Message, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions) (err, visibilityErr error) {
	ctx, cancel := context.WithCancel(ctx)
	heartbeat := make(chan error, 1)
	go func() {
		ticker := time.NewTicker(opts.Visibility / 2)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				heartbeat <- nil
				return
			case <-ticker.C:
				err := c.call(ctx, "extend visibility", func(ctx context.Context) error {
					_, err := c.sdk.ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{
						QueueUrl: aws.String(url), ReceiptHandle: msg.ReceiptHandle, VisibilityTimeout: seconds32(opts.Visibility),
					})
					return err
				})
				if err != nil && !errors.Is(err, context.Canceled) {
					cancel()
					heartbeat <- err
					return
				}
			}
		}
	}()
	defer func() {
		cancel()
		visibilityErr = <-heartbeat
	}()
	count, _ := strconv.Atoi(msg.Attributes[string(types.MessageSystemAttributeNameApproximateReceiveCount)])
	attrs := stringAttributes(msg.MessageAttributes)
	handlerCtx := ctx
	if c.deps.ExtractHeaders != nil {
		handlerCtx = c.deps.ExtractHeaders(ctx, attrs)
	}
	err = handler(handlerCtx, Message[[]byte]{ID: aws.ToString(msg.MessageId), Body: []byte(aws.ToString(msg.Body)),
		ReceiveCount: count, Attributes: attrs})
	return
}

func seconds32(duration time.Duration) int32 {
	seconds := duration / time.Second
	if seconds < 0 || seconds > math.MaxInt32 {
		return 0
	}
	return int32(seconds)
}
