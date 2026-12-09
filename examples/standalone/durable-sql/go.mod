module github.com/skolldire/go-engine/examples/standalone/durable-sql

go 1.27.0

require (
	github.com/go-sql-driver/mysql v1.11.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/skolldire/go-engine/database/atomic v0.1.0
	github.com/skolldire/go-engine/idempotency v0.1.0
	github.com/skolldire/go-engine/idempotency/mysql v0.1.0
	github.com/skolldire/go-engine/idempotency/postgres v0.1.0
	github.com/skolldire/go-engine/inbox v0.1.0
	github.com/skolldire/go-engine/inbox/mysql v0.1.0
	github.com/skolldire/go-engine/inbox/postgres v0.1.0
	github.com/skolldire/go-engine/outbox v0.1.0
	github.com/skolldire/go-engine/outbox/mysql v0.1.0
	github.com/skolldire/go-engine/outbox/postgres v0.1.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.9.0 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace (
	github.com/skolldire/go-engine/database/atomic => ../../../database/atomic
	github.com/skolldire/go-engine/idempotency => ../../../idempotency
	github.com/skolldire/go-engine/idempotency/mysql => ../../../idempotency/mysql
	github.com/skolldire/go-engine/idempotency/postgres => ../../../idempotency/postgres
	github.com/skolldire/go-engine/inbox => ../../../inbox
	github.com/skolldire/go-engine/inbox/mysql => ../../../inbox/mysql
	github.com/skolldire/go-engine/inbox/postgres => ../../../inbox/postgres
	github.com/skolldire/go-engine/outbox => ../../../outbox
	github.com/skolldire/go-engine/outbox/mysql => ../../../outbox/mysql
	github.com/skolldire/go-engine/outbox/postgres => ../../../outbox/postgres
)
