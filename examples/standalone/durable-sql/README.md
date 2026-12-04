# durable-sql

An integration consumer that runs `idempotency`, `inbox` and `outbox` against real PostgreSQL and MySQL databases. Each store shares a transaction with application data through `database/atomic`, and the test checks what each store does when that transaction commits and when it rolls back.

It is a test-only module: there is no binary to run.

## Running

The suite needs disposable databases. **It drops and recreates the `idempotency_keys`, `inbox`, `outbox` and `business` tables.** Each dialect runs only when its DSN is set and is skipped otherwise:

| Dialect | Driver | Variable |
|---|---|---|
| PostgreSQL | `pgx` | `GO_ENGINE_TEST_POSTGRES_DSN` |
| MySQL | `go-sql-driver/mysql` | `GO_ENGINE_TEST_MYSQL_DSN` |

```bash
cd examples/standalone/durable-sql
GO_ENGINE_TEST_POSTGRES_DSN='postgres://user:pass@127.0.0.1:5432/scratch' \
GO_ENGINE_TEST_MYSQL_DSN='user:pass@tcp(127.0.0.1:3306)/scratch' \
GOWORK=off go test -race -count=1 ./...
```

The schemas are read from the modules themselves (`idempotency/<dialect>/schema.sql`, `inbox/<dialect>/schema.sql` and `outbox/<dialect>/schema.sql`), so the test always applies the DDL that ships with them. Every dialect gets a 30-second budget.

## What it covers

- **idempotency**: a claim made inside a business transaction, with a one-hour retention and a 32-byte response limit.
- **inbox**: accepting a message inside the transaction that applies its effect, with a one-hour retention.
- **outbox**: writing an event (maximum `Sequence`, headers included) next to a business row in one transaction, then claiming it through the store with a one-minute lease.
- **No leaks**: `TestNoLeaks` fails if the runtime's `goroutineleak` profile is unavailable or reports a leaked goroutine.

The module is listed in `modules.tsv`; `./scripts/modules.sh table` shows its track and checks.
