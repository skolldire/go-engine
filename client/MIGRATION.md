# Migration to typed client

This is an experimental candidate. pkg/core/client and its consumers remain
unchanged; nothing is retired, aliased or automatically migrated here.

| Existing API/behavior | New responsibility |
|---|---|
| BaseClient embedding / BaseConfig | Own transport plus typed Do or a prebuilt chain |
| Execute returning any | Operation[T] returns the concrete T |
| Invocation.Client | Invocation.Component; new type, no alias |
| Chain(middleware...)(base) | Chain[T](terminal, middleware...) returns handler/error |
| Nil middleware ignored | ErrInvalidCall; remove absent wrappers before construction |
| Mutable Use | Build a new chain explicitly and own publication/synchronization |
| SetServiceName / SetLogging | Explicit fixed labels and optional caller-owned wrappers |
| Timeout default 10s or preserved caller deadline | Caller supplies context or explicit deadline wrapper |
| Logging / retry / breaker implied by configuration | Separate explicit wrappers; not included here |
| SafeTypeAssert[T] | No assertion required for typed result |

## Before

```go
raw, err := base.Execute(ctx, "Fetch", func(ctx context.Context) (any, error) {
    return transport.Fetch(ctx)
})
if err != nil { return Record{}, err }
return legacy.SafeTypeAssert[Record](raw)
```

## After

```go
return client.Do(ctx, client.Invocation{
    Component: "repository", Operation: "Fetch",
}, func(ctx context.Context) (Record, error) {
    return transport.Fetch(ctx)
})
```

The new call preserves the original context/result/error; it does not derive the
legacy timeout context. It also preserves a nonzero result returned with an error.
If the application needs a deadline, derive it explicitly and call its cancel.
No assumption that every middleware invokes next once is added.

For reuse, write a terminal and build once:

```go
terminal := func(ctx context.Context, _ client.Invocation,
    op client.Operation[Record]) (Record, error) { return op(ctx) }
handler, err := client.Chain(client.Handler[Record](terminal), first, second)
if err != nil { return err }
```

The caller of handler owns invocation preconditions. Only Do validates them.
No exported base handler/Validate/New/WithMiddleware is introduced. Resource and
concurrency ownership of wrappers stays with the application. Preserve causes,
context values and parent cancellation in wrappers. Do not introduce client into
config, concurrency or utilities, or apply per-statement retry wrappers inside Tx.


## D57 — Identificadores heredados

No hay aliases ni equivalencia automática. Las siguientes sustituciones requieren adaptar el caller al contrato del módulo.

| Identificador heredado completo | Sustituto | Ruptura |
|---|---|---|
| `pkg/core/client.BaseClient` | client.Handler[T] y dependencias del caller | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.ContextWithTimeout` | context.WithTimeout en el caller | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.Execute` | client.Do[T] / Handler[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.GetLogger` | Variable Logger del caller; sin getter | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.IsLoggingEnabled` | Logger.Enabled del caller | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.SetLogging` | Sin setter: middleware explícito | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.SetServiceName` | Invocation.Component por llamada | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseClient.Use` | client.Chain[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.BaseConfig` | Config del ensamblador; client no tiene Config | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.Chain` | client.Chain[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.DefaultTimeout` | Sin timeout implícito: contexto del caller | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.Handler` | client.Handler[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.Invocation` | client.Invocation (Component/Operation) | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.Middleware` | client.Middleware[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.NewBaseClient` | client.Chain[T] / Do[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.NewBaseClientWithName` | Invocation.Component explícito | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.Operation` | client.Operation[T] | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
| `pkg/core/client.SafeTypeAssert` | Sin equivalente: resultados T comprobados al compilar | Resultados tipados y dependencias explícitas; Do valida, sin lifecycle ni observabilidad implícita. |
