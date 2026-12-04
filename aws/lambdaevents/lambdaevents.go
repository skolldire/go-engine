// Package lambdaevents adapts Lambda invocations to Go handlers.
package lambdaevents

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/skolldire/go-engine/aws/queue"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Config controls record admission and optional instrumentation.
type Config struct {
	Workers        int
	DeadlineMargin time.Duration
	Dependencies   Dependencies
}

// DefaultConfig reserves time for the batch response and processes records serially.
func DefaultConfig() Config { return Config{Workers: 1, DeadlineMargin: 250 * time.Millisecond} }

// Delivery identifies a record and retains its original wire payload for a dead-letter sink.
type Delivery struct {
	Source, ARN, ID string
	Reason          string
	Body            []byte
	Headers         map[string]string
}

// Dependencies supplies optional record processing policies.
type Dependencies struct {
	ExtractHeaders func(context.Context, map[string]string) context.Context
	Tracer         trace.Tracer
	ForceFlush     func(context.Context) error
	OnError        func(error)
	DeadLetter     func(context.Context, Delivery) error
	Deduplicate    func(context.Context, Delivery, func(context.Context) error) error
	// MappingResponses returns configured response types for the caller's event source mapping.
	MappingResponses func(context.Context) ([]string, error)
}

// ValidateMapping checks the configured mapping before starting the Lambda runtime.
func (c Config) ValidateMapping(ctx context.Context) error {
	if c.Dependencies.MappingResponses == nil {
		return nil
	}
	responses, err := c.Dependencies.MappingResponses(ctx)
	if err != nil {
		return err
	}
	for _, r := range responses {
		if r == "ReportBatchItemFailures" {
			return nil
		}
	}
	return errors.New("lambda event source mapping must enable ReportBatchItemFailures")
}

func (c Config) validate() error {
	if c.Workers < 0 || c.Workers > 64 || c.DeadlineMargin < 0 {
		return errors.New("lambda workers must be between 0 and 64 and deadline margin must be nonnegative")
	}
	return nil
}

func (c Config) margin() time.Duration {
	if c.DeadlineMargin == 0 {
		return DefaultConfig().DeadlineMargin
	}
	return c.DeadlineMargin
}

type routedColdStart struct{}

func (c Config) invocation(ctx context.Context, source string, seen *atomic.Bool, trigger string) (context.Context, func()) {
	cold := !seen.Swap(true)
	if routed, ok := ctx.Value(routedColdStart{}).(bool); ok {
		cold = routed
	}
	started := ctx
	var span trace.Span
	if c.Dependencies.Tracer != nil {
		attrs := []attribute.KeyValue{attribute.String("faas.trigger", trigger), attribute.Bool("faas.coldstart", cold)}
		if invocation, ok := lambdacontext.FromContext(ctx); ok && invocation != nil {
			if invocation.AwsRequestID != "" {
				attrs = append(attrs, attribute.String("faas.invocation.id", invocation.AwsRequestID))
			}
			if invocation.InvokedFunctionArn != "" {
				invoked := invocation.InvokedFunctionArn
				parts := strings.SplitN(invoked, ":", 8)
				resource := strings.Join(parts[:min(len(parts), 7)], ":")
				if version := lambdacontext.FunctionVersion; version != "" && version != "$LATEST" {
					resource += ":" + version
				}
				attrs = append(attrs, attribute.String("cloud.resource_id", resource), attribute.String("aws.lambda.invoked_arn", invoked))
			}
		}
		name := source + " batch"
		if trigger == "http" {
			name = source + " invoke"
		}
		started, span = c.Dependencies.Tracer.Start(ctx, name, trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(attrs...))
	}
	execution := started
	cancel := func() {}
	if deadline, ok := ctx.Deadline(); ok {
		execution, cancel = context.WithDeadline(started, deadline.Add(-c.margin()))
	}
	return execution, func() {
		cancel()
		if span != nil {
			span.End()
		}
		if c.Dependencies.ForceFlush != nil {
			deadline := time.Now().Add(c.margin() / 2)
			if outer, ok := ctx.Deadline(); ok {
				deadline = minTime(deadline, outer)
			}
			flush, stop := context.WithDeadline(context.WithoutCancel(ctx), deadline)
			defer stop()
			c.report(c.Dependencies.ForceFlush(flush))
		}
	}
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (c Config) report(err error) {
	if err != nil && c.Dependencies.OnError != nil {
		c.Dependencies.OnError(err)
	}
}

func process[T any](ctx context.Context, c Config, delivery Delivery, message T, decodeErr error, handler func(context.Context, T) error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	deps := c.Dependencies
	link := trace.SpanContextFromContext(ctx)
	if deps.ExtractHeaders != nil {
		ctx = deps.ExtractHeaders(ctx, maps.Clone(delivery.Headers))
	}
	var span trace.Span
	if deps.Tracer != nil {
		attrs := []attribute.KeyValue{
			attribute.String("messaging.operation.name", "process"),
			attribute.String("messaging.operation.type", "process"),
			attribute.String("messaging.system.name", "aws."+delivery.Source),
			attribute.String("messaging.message.id", delivery.ID),
		}
		if delivery.Source == "sqs" || delivery.Source == "sns" {
			name := delivery.ARN[strings.LastIndexByte(delivery.ARN, ':')+1:]
			if name != "" {
				attrs = append(attrs, attribute.String("messaging.destination.name", name))
			}
		}
		opts := []trace.SpanStartOption{trace.WithSpanKind(trace.SpanKindConsumer), trace.WithAttributes(attrs...)}
		if link.IsValid() && trace.SpanContextFromContext(ctx).IsRemote() {
			opts = append(opts, trace.WithLinks(trace.Link{SpanContext: link}))
		}
		ctx, span = deps.Tracer.Start(ctx, delivery.Source+" process", opts...)
		defer span.End()
	}
	err := queue.RunHandler(ctx, delivery, func(ctx context.Context, d Delivery) error {
		run := func(ctx context.Context) error {
			if decodeErr != nil {
				return queue.Permanent(decodeErr)
			}
			return handler(ctx, message)
		}
		var err error
		if deps.Deduplicate != nil && decodeErr == nil {
			err = deps.Deduplicate(ctx, d, run)
		} else {
			err = run(ctx)
		}
		if queue.IsPermanent(err) && deps.DeadLetter != nil {
			d.Reason = "permanent_failure"
			return deps.DeadLetter(ctx, d)
		}
		return err
	})
	if err != nil && span != nil {
		span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", err)))
		span.SetStatus(codes.Error, "record processing failed")
	}
	c.report(err)
	return err
}

func invalid(source string) error { return fmt.Errorf("invalid Lambda %s event", source) }
