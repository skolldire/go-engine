# telemetry/otlphttp

Create OTLP HTTP exporters independently and give them to the application
telemetry SDK. HTTPS selects TLS. Use an explicit http endpoint for local tests.
For HTTP, a collector path prefix is followed by /v1/traces or /v1/metrics.

```go
traces, err := otlphttp.NewTrace(ctx, otlphttp.DefaultConfig())
// Check err before transferring ownership.
processor := sdktrace.NewBatchSpanProcessor(traces)
```

Transfer the metric exporter to sdkmetric.NewPeriodicReader. Shut down
the owning processor or reader, or call Shutdown directly when retaining
ownership.
