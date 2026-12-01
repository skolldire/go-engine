package aws

import (
	"context"
	"errors"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/client"
	"github.com/skolldire/go-engine/retry"
)

// Middleware adapts a client middleware chain to an AWS service dependency.
func Middleware(component string, middleware ...client.Middleware[struct{}]) (core.Middleware, error) {
	if component == "" || len(component) > 128 {
		return nil, &ConfigError{Field: "Component", Reason: "must contain between 1 and 128 bytes"}
	}
	chain, err := client.Chain(func(ctx context.Context, _ client.Invocation, operation client.Operation[struct{}]) (struct{}, error) {
		return operation(ctx)
	}, middleware...)
	if err != nil {
		return nil, err
	}
	return func(operation string, call func(context.Context) error) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := chain(ctx, client.Invocation{Component: component, Operation: operation}, func(ctx context.Context) (struct{}, error) {
				return struct{}{}, call(ctx)
			})
			return err
		}
	}, nil
}

// DefaultRetryConfig bounds retries for AWS resource resolution and reads.
func DefaultRetryConfig() retry.Config {
	cfg := retry.DefaultConfig()
	cfg.MaxRetries = 2
	cfg.TotalTimeout = 8 * time.Second
	return cfg
}

// RetryReads applies retry to read operations when AWS reports throttling or timeout.
// The returned decorator calls writes and delivery operations once.
func RetryReads(cfg retry.Config) (core.Middleware, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return func(operation string, call func(context.Context) error) func(context.Context) error {
		switch operation {
		case "resolve queue", "get object", "check object", "list objects", "list topics", "get parameter", "get item", "query table", "list user pools", "list app clients":
		default:
			return call
		}
		return func(ctx context.Context) error {
			_, err := retry.Do(ctx, cfg, func(err error) retry.Decision {
				if errors.Is(err, core.ErrThrottled) || errors.Is(err, core.ErrTimeout) {
					return retry.DecisionRetry
				}
				return retry.DecisionStop
			}, func(ctx context.Context) (struct{}, error) { return struct{}{}, call(ctx) })
			return err
		}
	}, nil
}
