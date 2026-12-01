# Migration

| Legacy identifier or capability | Replacement | Behavior change |
|---|---|---|
| `cap:otel.otlp-grpc-export` | `otlpgrpc.NewTrace` and `otlpgrpc.NewMetrics` | Build exporters explicitly before composing providers. |
| `pkg/telemetry/otel.NewProvider` | Exporters from `telemetry/otlpgrpc` with a trace processor and metric reader | The application selects the transport and owns shutdown until ownership is transferred. |
