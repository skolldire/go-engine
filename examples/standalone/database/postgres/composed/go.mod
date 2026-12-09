module example.com/l11-postgres-composed

go 1.27.0

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.9.0 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/database/postgres => ../../../../../database/postgres

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic

require (
	github.com/jackc/pgx/v5 v5.13.0
	github.com/skolldire/go-engine/database/postgres v0.1.2
	github.com/skolldire/go-engine/health v0.1.0
)

replace github.com/skolldire/go-engine/health => ../../../../../health
