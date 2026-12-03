# database/postgres — D59 candidate

Approved D59, not published. Go 1.27.0+. No engine, logging, telemetry, retries,
providers or legacy imports. Configuration literals are validated without filling
zeros. Defaults and public signatures are in go doc and the approved design at
../../proposals/L11-D59-SQL.md in the repository.

Requires atomic and pgx/v5 v5.11.0. Connector(cfg,deps) requires a caller-prepared
*pgx.ConnConfig, copies it and overwrites explicit identity/security/runtime policy.
The module never calls ParseConfig or reads PG*. The application is responsible
for how its injected config was created; use the SDK parser before injecting it,
not a literal missing SDK-private initialization. No global environment mutation.
Default port5432, connect5s, TLS verify-full, atomic default pool. Host/database/
username are explicit. No DSN, credential provider or certificate files. TLSConfig
is borrowed and cloned; callers must not mutate shared certificate pools during
use. verify-ca verifies the chain without hostname, require explicitly encrypts
without identity verification; disable is explicit. Native fallback hosts and
borrowed callbacks are removed. No failover or query wrapper.

## Validation and examples

Independent examples: ../../examples/standalone/database/postgres/{minimal,composed}.
Use GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly after preparing
cache. Generic commands: make check-module M=database/postgres MODE=deps|consumers|quick|stress|fuzz|bench.
Real server acceptance is isolated in harness/sql-integration. No omitted test
counts as passed; see RELEASE_NOTES.md for actual execution and limitations.

## Public API and ownership

`DefaultConfig() Config`, `Config.Validate() error`,
`Connector(Config, Dependencies) (driver.Connector,error)`,
`Open(context.Context,Config,Dependencies) (*atomic.Pool,error)`.
Local ConfigError{Field,Reason} unwraps ErrInvalidConfig. Pool configuration and
context failures retain atomic sentinels; native causes retain errors.Is/As.
No errors are intended as public HTTP responses. Open owns only the returned
pool; TLS/key material remains borrowed under native Clone semantics and must
not be mutated during use. Initialization validates before opening; failed Ping
closes the new pool. A literal/zero-value Pool is not supported.

```go
native, err := pgx.ParseConfig("sslmode=disable") // application owns SDK parsing and any PG*/file reads
if err != nil { return err }
cfg := postgres.DefaultConfig()
cfg.Host, cfg.Database, cfg.Username = host, database, username
cfg.Password = password
pool, err := postgres.Open(ctx, cfg, postgres.Dependencies{ConnConfig: native})
if err != nil { return err }
defer pool.Close() // application coordinates when resources stop being used
// Native query context and Rows.Close belong to the caller.
```

The application's parser setting does not weaken the module's default verify-full
policy: explicit Config/TLS overwrite the injected initialization carrier. Native
callbacks/tracers, fallback endpoints and prior runtime parameters are removed;
Schema is quoted as one identifier, preserving case. No claim of arbitrary SDK
option passthrough or support for sqlc's native pgx/v5 generation mode.

Applications with short-lived credentials can supply
`Dependencies.PasswordProvider`. The callback runs once for each new
physical connection and may be called concurrently. Keep `Config.Password`
empty when using it. See the [RDS IAM provider](../../engine/providers/aws/rds)
for an integration that requires verified TLS.
