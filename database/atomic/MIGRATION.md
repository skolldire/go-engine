# Migration — D59

Legacy sqlcdb.New/NewWithConnector → backend.Open/atomic.Open; NewWithDB ownership transfer → atomic.Borrow (Close no-op).
Legacy zero normalization → explicit DefaultConfig plus Validate.
BaseClient logging/retry → caller-selected observation outside native SQL.
TxWithOptions/InTx → Pool.Tx and caller queries.WithTx(tx); no callback replay.
Stats/DB use native sql.DB; ErrNotFound → sql.ErrNoRows.
Provider sqlc_clients → sql.instances (D57), providers remain L20. GORM remains L12.
No aliases, legacy edits or claimed equivalence for unexecuted integrations.

## Identificadores L11

| Origen completo | Sustituto | Ruptura |
|---|---|---|
| `database/sqlc/pkg/database/sqlcdb.Client` | atomic.Pool | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.Close` | Pool.Close (Borrow no cierra el DB prestado) | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.DB` | Pool.DB | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.Driver` | backend elegido por el caller; sin getter Driver | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.ExecContext` | Pool.DB().ExecContext | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.Ping` | Pool.Check | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.PrepareContext` | Pool.DB().PrepareContext | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.QueryContext` | Pool.DB().QueryContext | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.QueryRowContext` | Pool.DB().QueryRowContext | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.Stats` | Pool.Stats | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.Tx` | Pool.Tx con opciones nil | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Client.TxWithOptions` | Pool.Tx con *sql.TxOptions | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Config` | atomic.Config y backend.Config | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.DBTX` | atomic.DBTX | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.DefaultConnMaxLifetime` | atomic.DefaultConfig().MaxLifetime | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.DefaultMaxIdleConnections` | atomic.DefaultConfig().MaxIdle | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.DefaultMaxOpenConnections` | atomic.DefaultConfig().MaxOpen | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.DefaultTimeout` | atomic.DefaultConfig().OperationTimeout | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.ErrConnection` | causa nativa conservada; sin centinela universal | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.ErrNoDriver` | backend explícito / atomic.ErrInvalidCall | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.ErrNotFound` | sql.ErrNoRows | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.ErrTransaction` | causa original / atomic.CommitError | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.InTx` | Pool.Tx y queries.WithTx(tx) del caller | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.IsNotFound` | errors.Is(err,sql.ErrNoRows) | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.New` | backend.Open | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.NewWithConnector` | atomic.Open | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.NewWithDB` | atomic.Borrow | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |
| `database/sqlc/pkg/database/sqlcdb.Service` | atomic.Pool y interfaces mínimas del caller | Defaults explícitos; sin logger/retry/timeout de queries implícitos. Ownership y error de commit según D59. |


| Capacidad heredada | Sustituto | Ruptura |
|---|---|---|
| `cap:sqlc.tx-rollback-on-panic` | Pool.Tx + queries.WithTx(tx) | Sin retry; rollback también en Goexit; errores de commit conservadores. |
| `cap:sql.dialects-d33` | postgres/mysql/sqlite nativos | MariaDB mediante Flavor; SQLite modernc sin CGO, writer1 y reader separado; no implica GORM o providers. |
