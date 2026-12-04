module example.com/l12-postgres-composed

go 1.27.0

require (
	github.com/jackc/pgx/v5 v5.11.0
	github.com/skolldire/go-engine/database/gorm v0.1.0
	github.com/skolldire/go-engine/database/gorm/postgres v0.1.0
	github.com/skolldire/go-engine/database/postgres v0.1.0
	github.com/skolldire/go-engine/health v0.1.0
	gorm.io/gorm v1.31.2
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	gorm.io/driver/postgres v1.6.3 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../database/atomic

replace github.com/skolldire/go-engine/database/gorm => ../../../../../../database/gorm

replace github.com/skolldire/go-engine/database/gorm/postgres => ../../../../../../database/gorm/postgres

replace github.com/skolldire/go-engine/database/postgres => ../../../../../../database/postgres

replace github.com/skolldire/go-engine/health => ../../../../../../health
