# Migration

| Legacy identifier | Replacement | Behavior change |
|---|---|---|
| `pkg/telemetry/otel.NewMiddleware` | `router/otel.New` returns `router.Middleware` | Supply trace and meter providers and propagation explicitly. HTTP attributes and measurements follow otelhttp conventions. Register with `mux.Use` before freezing the router. |
