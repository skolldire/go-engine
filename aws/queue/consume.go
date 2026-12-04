package queue

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// ErrMessageTimeout indicates that a delivery exhausted its processing budget.
var ErrMessageTimeout = errors.New("SQS message processing budget expired")

// ConsumeOptions controls worker concurrency, long polling and visibility.
type ConsumeOptions struct {
	Workers    int
	BatchSize  int
	AckWindow  time.Duration
	RetryBase  time.Duration
	RetryMax   time.Duration
	Envelope   Envelope
	DeadLetter func(context.Context, DeadLetterDelivery) error
	Poll       time.Duration
	Visibility time.Duration
	// MessageTimeout bounds delivery processing from receipt, including FIFO wait.
	MessageTimeout time.Duration
	// TransportAttempts limits retryable polling, visibility and acknowledgement calls.
	// Zero preserves the default policy for each operation.
	TransportAttempts int
	// OnHandlerError optionally observes individual failures. It must be concurrency-safe.
	OnHandlerError func(error)
}

// DeadLetterDelivery contains the original message and a safe failure classification.
type DeadLetterDelivery struct {
	Message[[]byte]
	Reason string
}

// DefaultConsumeOptions starts one worker with bounded polling and visibility.
func DefaultConsumeOptions() ConsumeOptions {
	return ConsumeOptions{Workers: 1, BatchSize: 10, AckWindow: 10 * time.Millisecond, Poll: 10 * time.Second, Visibility: 30 * time.Second}
}

func (o ConsumeOptions) validate(timeout time.Duration) error {
	switch {
	case o.MessageTimeout < 0 || o.TransportAttempts < 0 || o.TransportAttempts > 10:
		return &ConfigError{"Transport", "requires a nonnegative message timeout and 0 to 10 attempts"}
	case o.BatchSize < 0 || o.BatchSize > 10:
		return &ConfigError{"BatchSize", "must be between 0 and 10"}
	case o.AckWindow < 0 || o.AckWindow >= o.Visibility/2:
		return &ConfigError{"AckWindow", "must be nonnegative and below half of Visibility"}
	case o.RetryBase < 0 || o.RetryMax < o.RetryBase || o.RetryMax > 12*time.Hour || o.RetryBase%time.Second != 0 || o.RetryMax%time.Second != 0:
		return &ConfigError{"Retry", "requires whole seconds, with base <= max <= 12 hours"}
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
	batchSize := max(1, opts.BatchSize)
	var pollers sync.WaitGroup
	for capacity := opts.Workers; capacity > 0; capacity -= batchSize {
		limit := min(capacity, batchSize)
		pollers.Go(func() {
			for ctx.Err() == nil {
				if err := c.consumeBatch(ctx, url, handler, opts, limit); err != nil {
					c.forget(url, err)
					finish(err)
					return
				}
			}
		})
	}
	pollers.Wait()
	return context.Cause(ctx)
}

func (c *Client) consumeBatch(ctx context.Context, url string, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions, limit int) error {
	if c.deps.Admission != nil {
		release, err := c.deps.Admission.Acquire(ctx, int64(limit))
		if err != nil {
			return err
		}
		if release == nil {
			return &ConfigError{"Admission", "successful acquire must return a release function"}
		}
		defer release()
	}
	var messages []types.Message
	err := retryTransport(ctx, opts.TransportAttempts, func() error {
		return c.call(ctx, "receive messages", func(ctx context.Context) error {
			out, err := c.sdk.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
				QueueUrl: aws.String(url), MaxNumberOfMessages: int32(min(10, max(1, limit))), WaitTimeSeconds: seconds32(opts.Poll),
				VisibilityTimeout: seconds32(opts.Visibility), MessageAttributeNames: []string{"All"},
				MessageSystemAttributeNames: []types.MessageSystemAttributeName{types.MessageSystemAttributeNameApproximateReceiveCount, types.MessageSystemAttributeNameMessageGroupId},
			})
			if err == nil {
				messages = out.Messages
			}
			return err
		})
	})
	if err != nil || len(messages) == 0 {
		return err
	}
	return c.processBatch(ctx, url, messages, handler, opts)
}

type delivery struct {
	index   int
	message types.Message
	ctx     context.Context
	cancel  context.CancelCauseFunc
}

func (c *Client) processBatch(ctx context.Context, url string, messages []types.Message, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions) error {
	active := make(map[int]delivery, len(messages))
	items := make([]delivery, len(messages))
	groups := make(map[string][]int, len(messages))
	var mu sync.Mutex
	for i, msg := range messages {
		parent := ctx
		stop := func() {}
		if opts.MessageTimeout > 0 {
			parent, stop = context.WithTimeoutCause(ctx, opts.MessageTimeout, ErrMessageTimeout)
		}
		msgCtx, cancel := context.WithCancelCause(parent)
		items[i] = delivery{i, msg, msgCtx, func(err error) { cancel(err); stop() }}
		active[i] = items[i]
		group := strconv.Itoa(i)
		if strings.HasSuffix(c.cfg.Name, ".fifo") {
			group = msg.Attributes[string(types.MessageSystemAttributeNameMessageGroupId)]
		}
		groups[group] = append(groups[group], i)
	}
	heartbeatCtx, stop := context.WithCancel(ctx)
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		ticker := time.NewTicker(opts.Visibility / 2)
		defer ticker.Stop()
		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				c.extendBatch(heartbeatCtx, url, active, opts)
				mu.Unlock()
			}
		}
	}()
	acks := make(chan delivery, len(messages))
	var workers sync.WaitGroup
	for _, indices := range groups {
		workers.Go(func() {
			blocked := false
			for _, i := range indices {
				item := items[i]
				if !blocked && item.ctx.Err() == nil {
					blocked = !c.processDelivery(ctx, url, item, handler, opts, func() {
						mu.Lock()
						delete(active, i)
						mu.Unlock()
					})
					if !blocked {
						acks <- item
					}
				} else {
					if cause := context.Cause(item.ctx); cause != nil && ctx.Err() == nil && opts.OnHandlerError != nil {
						opts.OnHandlerError(cause)
					}
					mu.Lock()
					delete(active, i)
					mu.Unlock()
					blocked = true
				}
				if blocked {
					item.cancel(nil)
				}
			}
		})
	}
	go func() { workers.Wait(); close(acks) }()
	err := c.flushAcks(ctx, url, acks, opts, func(items []delivery) []types.Message {
		var visibilityErrors []error
		var messages []types.Message
		mu.Lock()
		for _, item := range items {
			if _, ok := active[item.index]; ok && !errors.Is(context.Cause(item.ctx), ErrMessageTimeout) {
				messages = append(messages, item.message)
				delete(active, item.index)
			} else {
				visibilityErrors = append(visibilityErrors, context.Cause(item.ctx))
			}
			delete(active, item.index)
			item.cancel(nil)
		}
		mu.Unlock()
		if opts.OnHandlerError != nil {
			for _, err := range visibilityErrors {
				opts.OnHandlerError(err)
			}
		}
		return messages
	})
	stop()
	<-heartbeatDone
	return err
}

func (c *Client) processDelivery(ctx context.Context, url string, item delivery, handler func(context.Context, Message[[]byte]) error, opts ConsumeOptions, unregister func()) bool {
	count, _ := strconv.Atoi(item.message.Attributes[string(types.MessageSystemAttributeNameApproximateReceiveCount)])
	count = max(1, count)
	attrs := stringAttributes(item.message.MessageAttributes)
	message := Message[[]byte]{ID: aws.ToString(item.message.MessageId), Body: []byte(aws.ToString(item.message.Body)), ReceiveCount: count, Attributes: attrs}
	handlerCtx := item.ctx
	if c.deps.ExtractHeaders != nil {
		handlerCtx = c.deps.ExtractHeaders(handlerCtx, attrs)
	}
	err := RunHandler(handlerCtx, message, handler)
	if IsPermanent(err) && opts.DeadLetter != nil && item.ctx.Err() == nil {
		err = RunHandler(handlerCtx, DeadLetterDelivery{Message: message, Reason: "permanent_failure"}, opts.DeadLetter)
	}
	if cause := context.Cause(item.ctx); cause != nil && (ctx.Err() == nil || !errors.Is(cause, context.Cause(ctx))) {
		err = cause
	}
	if err == nil {
		return true
	}
	unregister()
	if opts.OnHandlerError != nil {
		opts.OnHandlerError(err)
	}
	if opts.RetryBase > 0 && ctx.Err() == nil {
		delay := retryDelay(count, opts.RetryBase, opts.RetryMax)
		visibilityErr := c.call(ctx, "delay failed delivery", func(ctx context.Context) error {
			_, err := c.sdk.ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{QueueUrl: aws.String(url), ReceiptHandle: item.message.ReceiptHandle, VisibilityTimeout: seconds32(delay)})
			return err
		})
		if visibilityErr != nil && opts.OnHandlerError != nil {
			opts.OnHandlerError(visibilityErr)
		}
	}
	return false
}

func seconds32(duration time.Duration) int32 {
	seconds := duration / time.Second
	if seconds < 0 || seconds > math.MaxInt32 {
		return 0
	}
	return int32(seconds)
}
