# Migrate the legacy MySQL and MariaDB configuration

| Legacy identifier | Migration with API changes |
|---|---|
| `database/sql/pkg/database/gormsql.Config` | Configure the SQL connector, pool and dialect separately. |
| `database/sql/pkg/database/gormsql.New` | Construct this dialect with `New(pool, DefaultConfig())` and pass it to the GORM wrapper. |

See the [full identifier mapping](../MIGRATION.md).
