# SQL integration tests

Go 1.27.0+, kind harness/track none. Public modules only; no access to private helpers.
SDK dependencies stay here, not in atomic. Generated sqlc1.30.0 fixtures live in
fixtures/sqlitequeries, generated with the official sqlc/sqlc:1.30.0 image:

```sh
docker run --rm -v "$PWD/fixtures:/src" -w /src sqlc/sqlc:1.30.0 generate
```

Servers actually qualified: PostgreSQL17.6, MySQL8.4.6, MariaDB11.8.3, Linux ARM64
containers; Go tests run on macOS ARM64, not Linux. All servers are isolated,
loopback ephemeral ports, database/user l11 and disposable password l11test.
Start disposable databases with the same credentials used by the standalone SQL examples:

```sh
docker run -d --name l11-postgres -e POSTGRES_PASSWORD=l11test -e POSTGRES_USER=l11 -e POSTGRES_DB=l11 -p 127.0.0.1::5432 postgres:17.6
docker run -d --name l11-mysql -e MYSQL_ROOT_PASSWORD=l11test -e MYSQL_DATABASE=l11 -e MYSQL_USER=l11 -e MYSQL_PASSWORD=l11test -p 127.0.0.1::3306 mysql:8.4.6
docker run -d --name l11-mariadb -e MARIADB_ROOT_PASSWORD=l11test -e MARIADB_DATABASE=l11 -e MARIADB_USER=l11 -e MARIADB_PASSWORD=l11test -p 127.0.0.1::3306 mariadb:11.8.3
```

Wait for native readiness, then use explicit addresses:

```sh
export GO_ENGINE_TEST_POSTGRES_ADDR=$(docker port l11-postgres 5432/tcp)
export GO_ENGINE_TEST_MYSQL_ADDR=$(docker port l11-mysql 3306/tcp)
export GO_ENGINE_TEST_MARIADB_ADDR=$(docker port l11-mariadb 3306/tcp)
GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -race -count=10 -v ./...
GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 go test -race -count=10 ./...
HARNESSSQLINTEGRATION_STRESS=1 GOWORK=off go test -race -count=10 ./...
```

Without explicit addresses, server tests SKIP; that is not integration acceptance.
The SQLC fixture uses an actual in-memory SQLite engine even without servers.
Stress is a separate campaign: repeated composition with8 concurrent workers and10
transactions each per backend, with pool closure between runs. Typed callback
causes, commit/rollback, cancellation, UTC session policy, SQLC WithTx/ErrNoRows,
PG* sentinels after caller parsing, and goroutineleak are checked. No test needs
precision sleeps or shared persistent services. TLS chain policy has unit tests
in postgres; no claim is made to an exhaustive server-version/TLS matrix.

Clean up only owned containers:

```sh
docker rm -f l11-postgres l11-mysql l11-mariadb
```

Source/image hashes and actual outcomes are in module RELEASE_NOTES and RELEASING.
No engine, GORM, SQL migrations library or sqlc tool dependency in production.
