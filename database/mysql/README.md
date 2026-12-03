# database/mysql — D59 candidate

Approved D59, not published. Go 1.27.0+. No engine, logging, telemetry, retries,
providers or legacy imports. Configuration literals are validated without filling
zeros. Defaults and public signatures are in go doc and the approved design at
../../proposals/L11-D59-SQL.md in the repository.

Requires atomic and go-sql-driver/mysql v1.10.2. Default port3306, connect5s,
Flavor mysql, Charset utf8mb4, Timezone UTC, TLS verify-full. Flavor mysql/mariadb
is caller-selected, not autodetected. Capabilities returns the portable subset:
placeholder ?, Returning=false (not a claim that every MariaDB version lacks it).
Connector uses native.NewConnector and directly injected cloned TLS, never global
TLS registration. No DSN or automatic credentials. require encrypts without peer
identity verification; disable is explicit. Normal queries use Pool.DB().

## Validation and examples

Independent examples: ../../examples/standalone/database/mysql/{minimal,composed}.
Use GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly after preparing
cache. Generic commands: make check-module M=database/mysql MODE=deps|consumers|quick|stress|fuzz|bench.
Real server acceptance is isolated in harness/sql-integration. No omitted test
counts as passed; see RELEASE_NOTES.md for actual execution and limitations.

Approved UTC precision: Timezone must be exactly UTC; no IANA zone files are read. Charset is one ASCII identifier; the server validates actual support. Driver ParseTime is enabled.

Timezone UTC configures both native ParseTime location and session time_zone to the fixed offset +00:00 on each connection, without server IANA timezone tables.

The connector has a per-instance quiet native logger: no global mysql.SetLogger, automatic SDK stderr diagnostics or hidden application logger. Returned native errors remain observable by the caller.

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
cfg := mysql.DefaultConfig()
cfg.Host, cfg.Database, cfg.Username = host, database, username
cfg.Password = password
cfg.Flavor = "mariadb" // choose explicitly; no autodetection
pool, err := mysql.Open(ctx, cfg, mysql.Dependencies{})
if err != nil { return err }
defer pool.Close()
```

For private certificate authorities, inject a prepared *tls.Config with RootCAs;
no certificate files or named TLS registry are selected inside the module. Caller
callbacks/key material in TLS retain their own lifecycle and safety requirements.
