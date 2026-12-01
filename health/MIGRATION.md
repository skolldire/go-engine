# Migration from pkg/health

Legacy pkg/health, engine/family/preset consumers remain unchanged. No alias, compatibility bridge or deprecation is introduced.

Before: NewService(cfg, logger.Service).Register(...) appends without validation; GetStatus spawns fresh goroutines on every poll and copies errors into DependencyStatus.Error; NewHTTPHandler mounts endpoints and concrete Redis/SQL/HTTP checkers live in the same core.

After:

```go
cfg := health.DefaultConfig()
registry, err := health.New(cfg)
// Handle err.
err = registry.Register("database", health.CheckerFunc(db.PingContext))
// Handle err. Register everything before evaluation.
report, err := registry.Ready(ctx) // ErrNotReady is the probe failure.
diagnostic, err := registry.Check(ctx) // inspect diagnostic.Checks[i].Err privately.
```

| Legacy behavior | New contract |
|---|---|
| Timeout0 normalized to5s | seed DefaultConfig; literal zero invalid |
| logger dependency/automatic logging | no logger; caller logs private Err explicitly |
| unlimited/duplicate names | unique ASCII names1..128 bytes, MaxChecks |
| registration during evaluation | first Ready/Check freezes, including nil invocation |
| one goroutine/check/query | live slots survive timeouts; busy entry gets no replacement |
| IsLive/IsReady/GetStatus | Live, Ready probe with ErrNotReady, Check diagnostic |
| failed dependency becomes public error text | fixed Reason + original Err with json:"-" |
| adapter/checker construction in core | caller CheckerFunc or later adapter module |
| HTTP handlers in core | future router/operations owns endpoints/response policy |
| checker panic crashes process | local PanicError with Value/Stack/Goexit, fixed Error/Is(ErrPanic) |

Do not return or serialize Err, Value or Stack from public endpoints. Standard json.Marshal(Report) omits them; custom response mapping must preserve that privacy boundary. Err retains original identity for trusted logs; reports are independent outer snapshots, not deep clones of errors. A checker ignoring context cannot be killed: it keeps its entry/slot until it terminates. The new registry bounds replacements rather than promising forceful cancellation.

Report fields/status/error semantics and duration units differ from the old HealthResponse/HealthStatus types; there is no equivalence promise. Frozen sets, shared evaluation admission budget and explicit limits should be reviewed when moving an application later.


## D57 — Identificadores heredados

No hay aliases ni equivalencia automática. Las siguientes sustituciones requieren adaptar el caller al contrato del módulo.

| Identificador heredado completo | Sustituto | Ruptura |
|---|---|---|
| `cap:yaml.health` | health.New / Registry / Report | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.CheckResult` | health.CheckResult | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.CheckStatusError` | health.Status("down") / Reason("failed") | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.CheckStatusOK` | health.Status("up") / Reason("ok") | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.Checker` | health.Checker | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.CheckerFunc` | health.CheckerFunc | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.CheckerFunc.Check` | CheckerFunc.Check | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.Config` | health.Config | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.DefaultTimeout` | health.DefaultConfig().Timeout | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.DependencyStatus` | health.CheckResult | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthResponse` | health.Report | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthService` | *health.Registry | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthService.GetStatus` | Registry.Check(ctx) | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthService.IsLive` | Registry.Live() | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthService.IsReady` | Registry.Ready(ctx) | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthService.Register` | Registry.Register(name, checker) | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthStatus` | health.Report | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthStatusHealthy` | Report.Ready == true | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.HealthStatusUnhealthy` | Report.Ready == false | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.NewService` | health.New | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.Service` | *health.Registry | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.Status` | health.Status | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.StatusDown` | health.Status("down") | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
| `pkg/health.StatusUp` | health.Status("up") | Checks con nombres únicos y límites; registro congelado en primera evaluación, Err privado y timeout cero inválido. |
