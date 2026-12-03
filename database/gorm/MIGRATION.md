# Migrate the legacy GORM adapter

Import `github.com/skolldire/go-engine/database/gorm` and assemble an explicit
dialect and SQL pool. The native query chain is returned by `WithContext`.
Inspect the SDK result's Error and RowsAffected.

| Legacy identifier | Migration with API changes |
|---|---|
| `database/sql/pkg/database/gormsql.Config` | Start from DefaultConfig. Move pool capacity, lifetime and operation timeout under Pool. Supply a dialector independently. |
| `database/sql/pkg/database/gormsql.DBClient` | Use Client, which owns the dialector pool. |
| `database/sql/pkg/database/gormsql.DBClient.AutoMigrate` | Call Migrate explicitly as an operation outside startup. |
| `database/sql/pkg/database/gormsql.DBClient.Close` | Call Client.Close when the application shuts down. |
| `database/sql/pkg/database/gormsql.DBClient.Count` | Use Client.WithContext(ctx).Count(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Create` | Use Client.WithContext(ctx).Create(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.DB` | Call Client.DB to obtain the native GORM handle. |
| `database/sql/pkg/database/gormsql.DBClient.Delete` | Use Client.WithContext(ctx).Delete(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Exec` | Use Client.WithContext(ctx).Exec(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Find` | Use Client.WithContext(ctx).Find(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.First` | Use Client.WithContext(ctx).First(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Limit` | Use Client.WithContext(ctx).Limit(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Offset` | Use Client.WithContext(ctx).Offset(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Order` | Use Client.WithContext(ctx).Order(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Ping` | Call Client.Ping with the health-check context. |
| `database/sql/pkg/database/gormsql.DBClient.Preload` | Use Client.WithContext(ctx).Preload(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Raw` | Use Client.WithContext(ctx).Raw(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.Transaction` | Call Client.Transaction, passing a function receiving the native GORM transaction. |
| `database/sql/pkg/database/gormsql.DBClient.Update` | Call WithContext(ctx).Model(...).Updates(...) and inspect Error and RowsAffected. |
| `database/sql/pkg/database/gormsql.DBClient.Upsert` | Use a native clause.OnConflict with WithContext(ctx).Clauses(...).Create(...). |
| `database/sql/pkg/database/gormsql.DBClient.Where` | Use Client.WithContext(ctx).Where(...) and retain the native query result. |
| `database/sql/pkg/database/gormsql.DBClient.WithContext` | Call Client.WithContext before building a native query chain. |
| `database/sql/pkg/database/gormsql.DefaultConnMaxLifetime` | Read DefaultConfig().Pool.MaxLifetime (five minutes). |
| `database/sql/pkg/database/gormsql.DefaultMaxIdleConnections` | Read DefaultConfig().Pool.MaxIdle (ten). |
| `database/sql/pkg/database/gormsql.DefaultMaxOpenConnections` | Read DefaultConfig().Pool.MaxOpen (one hundred, override for SQLite). |
| `database/sql/pkg/database/gormsql.DefaultTimeout` | Read DefaultConfig().Pool.OperationTimeout (30 seconds). |
| `database/sql/pkg/database/gormsql.ErrConnection` | Match the native startup error or context cause. |
| `database/sql/pkg/database/gormsql.ErrNotFound` | Match the SDK gorm.ErrRecordNotFound. |
| `database/sql/pkg/database/gormsql.ErrTransaction` | Match the callback, native SQL or context error with errors.Is. |
| `database/sql/pkg/database/gormsql.New` | Call Open(ctx, cfg, dialector) or OpenWithLogger with an explicit slog logger. |
