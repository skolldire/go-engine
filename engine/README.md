# engine

Load an immutable configuration snapshot from explicit sources and let the
application own assembly and shutdown. Each provider returns a typed value.
Register owned resources on the zero-value LIFO stack as soon as they are
constructed.

```go
func run(ctx context.Context, deps engine.Dependencies) (err error) {
    snap, err := engine.Load(ctx, engine.DefaultConfig(), deps)
    if err != nil { return err }
    var resources engine.Stack
    defer func() {
        shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
        defer cancel()
        err = errors.Join(err, resources.Close(shutdown))
    }()

    open, err := openWorker(ctx, snap)
    if err != nil { return err }
    if err := resources.Defer("worker", open.Close); err != nil {
        return errors.Join(err, open.Close(ctx))
    }
    return open.Run(ctx)
}
```

The first caller to `Close` runs every callback synchronously. Completed
calls return the joined errors from that execution, and concurrent callers
can cancel their own wait. Cooperative closers receive the same shutdown
context. Give the stack a fresh shutdown deadline after the application
context is canceled. A panicking closer contributes `ErrCloserPanic`; its
panic value is omitted from diagnostics. Invoke `Close` outside the stack's
callbacks. If registering a closer fails, release that
resource in the caller.

For a named instance, seed the adapter's default configuration and call
`DecodeInstance(snapshot, section, name, &cfg)`. Use `InstanceNames` to
iterate a section's aliases in lexical order. A section can be dotted, such
as `aws.queue`, and the alias is a single segment such as `orders`.
