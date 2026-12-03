# database/sqlite — D59 candidate

Approved D59, not published. Go 1.27.0+. No engine, logging, telemetry, retries,
providers or legacy imports. Configuration literals are validated without filling
zeros. Defaults and public signatures are in go doc and the approved design at
../../proposals/L11-D59-SQL.md in the repository.

Requires atomic and modernc.org/sqlite v1.63.0; no CGO. Path required, ReadOnly=false,
TxLock=immediate, BusyTimeout5s; pool defaults override MaxOpen=MaxIdle=1. A writable
pool requires MaxOpen1. For parallel readers the caller opens a second pool on the
same file with ReadOnly=true, TxLock=deferred and explicit MaxOpen. No implicit
second pool or shared lifecycle. :memory: requires one connection and is not a
shared file between pools. Literal paths only, no arbitrary URI/pragmas. No WAL
or foreign_keys mode is silently enabled. Native connection opening cooperatively
checks ctx before entering driver.Open; it cannot forcibly interrupt that call.

## Validation and examples

Independent examples: ../../examples/standalone/database/sqlite/{minimal,composed}.
Use GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly after preparing
cache. Generic commands: make check-module M=database/sqlite MODE=deps|consumers|quick|stress|fuzz|bench.
Real server acceptance is isolated in harness/sql-integration. No omitted test
counts as passed; see RELEASE_NOTES.md for actual execution and limitations.

An in-memory database disappears when its last native connection closes, including a driver-discarded connection after cancellation. Use a file when state must survive connection replacement. `BusyTimeout` accepts whole milliseconds from 0 through 2,147,483,647, matching the native integer range. Zero disables the lock wait.

Connector performs URI escaping without opening files or resolving the current
directory. Relative paths are resolved by native opening; applications that may
change their working directory should supply absolute paths. Leading slashes and
literal spaces/# are preserved, never interpreted as a remote URI authority.

## Native use

```go
cfg := sqlite.DefaultConfig()
cfg.Path = databasePath // explicit caller selection, not environment/config lookup
writer, err := sqlite.Open(ctx, cfg)
if err != nil { return err }
defer writer.Close()
err = writer.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
    _, err := tx.ExecContext(ctx, "INSERT INTO orders(id) VALUES (?)", id)
    return err
})
```

Connector(Config) returns a driver.Connector without opening the file. Open takes
ownership of its native connections. ConfigError{Field,Reason} unwraps the local
ErrInvalidConfig; atomic/native errors retain their own causes. No API wraps
queries, schemas or application errors. Configure a separate read-only pool on
the same explicit file for parallel reads; close both in application order.
