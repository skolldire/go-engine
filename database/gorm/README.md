# GORM

Open an owned SQL pool with a GORM dialect. Set pool limits and the command
timeout through `Config.Pool`; use `TablePrefix` to namespace generated tables.
Initialize with `DefaultConfig()`. Pass an explicit slog logger to
`OpenWithLogger` for redacted execution events.

```go
client, err := gorm.Open(ctx, cfg, dialector)
if err != nil {
    return err
}
defer client.Close()
return client.WithContext(ctx).Create(&record).Error
```

The dialector supplies the SQL pool. Once initialization starts, ownership
transfers to the client. Construct a fresh pool with `sql.OpenDB(connector)`
and an L11 connector if using the bundled dialects. Use the pool settings from
that connector's config as `cfg.Pool` to preserve backend limits.

`Migrate(ctx, models...)` applies schema changes only when invoked.
`Transaction(ctx, fn)` rolls back when fn fails and preserves native GORM
transaction semantics. Ping, Migrate and Transaction honor the caller context
and `Pool.OperationTimeout`. Native queries take their deadline from the
context passed to WithContext. The startup probe uses `Pool.StartupTimeout`.
A caller-supplied dialect controls any additional initialization I/O.

Dialects for [PostgreSQL](postgres/README.md), [MySQL and MariaDB](mysql/README.md)
and [SQLite](sqlite/README.md) live in independent modules. See the
[standalone SQLite example](../../examples/standalone/database/gorm/composed).

## Behavior notes

The official MySQL and SQLite dialects run their version probe with `context.Background`. These adapters pass the caller's startup context instead, so initialization stays within the startup budget, and dialects with their own setup queries can use the same deadline.
