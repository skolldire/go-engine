# router/otel

Build HTTP server instrumentation with providers and propagation chosen by the
application. Reuse the middleware across requests.

```go
mw, err := routerotel.New(routerotel.DefaultConfig(), routerotel.Dependencies{
    TracerProvider: tp, MeterProvider: mp, Propagator: propagation.TraceContext{},
})
// Check err before installing mw.
err = mux.Use(mw)
```

The middleware records a stable operation name and delegates HTTP attributes,
traces and metrics to otelhttp. The application owns the provider lifecycle.
See [the standalone examples](../../examples/standalone/router/otel).
