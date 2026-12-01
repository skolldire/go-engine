# Migration

Legacy circuit_breaker and resilience stay unchanged, without new deprecations, aliases or equivalence wrappers.

Before:
```go
b := circuit_breaker.NewCircuitBreaker(circuit_breaker.Dependencies{
    Config: &circuit_breaker.Config{Name: "inventory"}, Log: log,
})
value, err := b.Execute(ctx, func() (any, error) { return read(ctx) })
```

After:
```go
cfg := circuitbreaker.DefaultConfig()
cfg.Name = "inventory"
b, err := circuitbreaker.New(cfg, circuitbreaker.Dependencies{Classify: classify})
if err != nil { return err }
value, err := circuitbreaker.Execute(ctx, b, read)
```

New is pure, defaults explicit and literals validated as supplied. Name has no implicit default. Typed operation receives the caller context. Partial values/errors remain intact; legacy discards values whenever an error exists. Pre-canceled calls never become admitted requests or remote failures.

Own State replaces gobreaker.State; StateHalfOpen spells half_open rather than the legacy presentation half-open. Stats is a generation snapshot, not a history. MaxRequests=100 becomes explicitly configured HalfOpenMax (default 1), bounding concurrent probes and required accumulated successes in that generation. Timeout becomes OpenTimeout; FailureRateThreshold becomes FailureRate. RequestThreshold and limits are uint64. Counts use completed Successes+Failures as denominator, excluding pending, ignored and abnormal calls; this deliberately changes opening behavior under concurrent load.

Caller classifies nonnil operation errors. Nonremote errors are Ignored, not Success. Caller cancellation usually is ignored; deadline expiry policy is application-specific. Panics and runtime.Goexit account as Panics and propagate without recover, rather than SDK panic-as-failure policy. HalfOpen with only Ignored/abnormal outcomes can persist indefinitely. Outstanding old-generation probes can continue physically; no global bulkhead or forced termination is promised.

Logging moves to future explicit wrappers. Future composition is retry outside breaker per attempt, not legacy resilience's breaker outside retry. Classify ErrOpen/ErrProbeLimit as Stop in retry. Unknown publication/commit outcome needs Reconcile, never a blind retry. Each application owns replay safety, timeout budget and SDK retry settings.

Proposed first version circuitbreaker/v0.1.0 is a local candidate. Manifests, publication and real-tag consumers are deferred; local replaces are not proof that go get resolves tags.


## D57 — Identificadores heredados

No hay aliases ni equivalencia automática. Las siguientes sustituciones requieren adaptar el caller al contrato del módulo.

| Identificador heredado completo | Sustituto | Ruptura |
|---|---|---|
| `pkg/utilities/circuit_breaker.CircuitBreaker` | *circuitbreaker.Breaker | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.CircuitBreaker.Execute` | circuitbreaker.Execute[T] / Breaker.Run | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.CircuitBreaker.State` | Breaker.State | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.CircuitBreaker.StateAsString` | string(Breaker.State()) | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.Config` | circuitbreaker.Config | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBFailureRateThreshold` | DefaultConfig().FailureRate | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBInterval` | DefaultConfig().Interval | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBMaxRequests` | DefaultConfig().HalfOpenMax | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBName` | Sin nombre implícito; identidad del caller | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBRequestThreshold` | DefaultConfig().RequestThreshold | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.DefaultCBTimeout` | DefaultConfig().OpenTimeout | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.Dependencies` | circuitbreaker.Dependencies | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.ErrCircuitOpen` | circuitbreaker.ErrOpen | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.ErrTooManyCalls` | circuitbreaker.ErrProbeLimit | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
| `pkg/utilities/circuit_breaker.NewCircuitBreaker` | circuitbreaker.New | Admisión y generaciones explícitas, clasificación del caller; panics propagados, sin logger interno. |
