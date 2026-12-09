module example.com/l12-mysql-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/database/gorm v0.1.2
	github.com/skolldire/go-engine/database/gorm/mysql v0.1.2
	github.com/skolldire/go-engine/database/mysql v0.1.1
	github.com/skolldire/go-engine/health v0.1.0
	gorm.io/gorm v1.31.2
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	gorm.io/driver/mysql v1.6.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../database/atomic

replace github.com/skolldire/go-engine/database/gorm => ../../../../../../database/gorm

replace github.com/skolldire/go-engine/database/gorm/mysql => ../../../../../../database/gorm/mysql

replace github.com/skolldire/go-engine/database/mysql => ../../../../../../database/mysql

replace github.com/skolldire/go-engine/health => ../../../../../../health
