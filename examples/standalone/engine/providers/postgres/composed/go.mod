module example.com/provider-postgres-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/postgres => ../../../../../../engine/providers/postgres

replace github.com/skolldire/go-engine/database/postgres => ../../../../../../database/postgres

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

replace github.com/skolldire/go-engine/config => ../../../../../../config

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/database/postgres v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/postgres v0.1.0
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.11.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../database/atomic
