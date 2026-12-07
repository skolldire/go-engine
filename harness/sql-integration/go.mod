module github.com/skolldire/go-engine/harness/sql-integration

go 1.27.0

require (
	github.com/jackc/pgx/v5 v5.13.0
	github.com/skolldire/go-engine/database/atomic v0.1.0
	github.com/skolldire/go-engine/database/mysql v0.1.0
	github.com/skolldire/go-engine/database/postgres v0.1.0
	github.com/skolldire/go-engine/database/sqlite v0.1.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.2.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.52.1-0.20261106145633-d407941a339a // indirect
	modernc.org/libc v1.83.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../database/atomic

replace github.com/skolldire/go-engine/database/postgres => ../../database/postgres

replace github.com/skolldire/go-engine/database/mysql => ../../database/mysql

replace github.com/skolldire/go-engine/database/sqlite => ../../database/sqlite
