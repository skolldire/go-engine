# MySQL and MariaDB GORM dialect

Pass an explicit `*sql.DB` to `New(pool, DefaultConfig())` and use the resulting
dialector with GORM. To reuse the connection settings of the corresponding L11
adapter, build the pool with `sql.OpenDB(connector)`. The SDK detects the server version under the startup deadline.

See the [standalone composition example](../../../examples/standalone/database/gorm/mysql/composed).
