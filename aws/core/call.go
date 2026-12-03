package core

import "context"

// Middleware decorates an AWS operation. A decorator may retry only when
// repetition is safe for the operation or the application supplies deduplication.
type Middleware func(operation string, call func(context.Context) error) func(context.Context) error

// Call applies a session timeout and the optional caller policy to an operation.
func Call[T any](ctx context.Context, session *Session, wrap Middleware, operation, resource string, fn func(context.Context) (T, error)) (T, error) {
	return callOperation(ctx, session, wrap, operation, resource, false, fn)
}

// CallRead marks an operation safe to repeat after throttling or a timeout.
func CallRead[T any](ctx context.Context, session *Session, wrap Middleware, operation, resource string, fn func(context.Context) (T, error)) (T, error) {
	return callOperation(ctx, session, wrap, operation, resource, true, fn)
}

type retryReadKey struct{}

// IsRetryableRead reports the current operation's declared retry safety.
func IsRetryableRead(ctx context.Context) bool {
	allowed, _ := ctx.Value(retryReadKey{}).(bool)
	return allowed
}

func callOperation[T any](ctx context.Context, session *Session, wrap Middleware, operation, resource string, read bool, fn func(context.Context) (T, error)) (T, error) {
	var value T
	if ctx == nil {
		return value, &ConfigError{Field: "Context", Reason: "is required"}
	}
	call := func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, session.Timeout())
		defer cancel()
		var err error
		value, err = fn(ctx)
		return OperationError(operation, resource, session.Region(), err)
	}
	if wrap == nil {
		wrap = session.wrap
	}
	if wrap != nil {
		call = wrap(operation, call)
	}
	if read || IsRetryableRead(ctx) {
		ctx = context.WithValue(ctx, retryReadKey{}, read)
	}
	err := call(ctx)
	return value, err
}
