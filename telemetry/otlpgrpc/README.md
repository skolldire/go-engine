# telemetry/otlpgrpc

Create OTLP GRPC exporters independently and give them to the application
telemetry SDK. HTTPS selects TLS. Use an explicit http endpoint for local tests.
The endpoint URL contains only the collector host and optional port.

```go
traces, err := otlpgrpc.NewTrace(ctx, otlpgrpc.DefaultConfig())
// Check err before transferring ownership.
processor := sdktrace.NewBatchSpanProcessor(traces)
```

Transfer the metric exporter to sdkmetric.NewPeriodicReader. Shut down
the owning processor or reader, or call Shutdown directly when retaining
ownership.
