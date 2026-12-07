module example.com/provider-mysql-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/mysql => ../../../../../../engine/providers/mysql

replace github.com/skolldire/go-engine/database/mysql => ../../../../../../database/mysql

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

replace github.com/skolldire/go-engine/config => ../../../../../../config

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/database/mysql v0.1.1
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/mysql v0.1.1
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../database/atomic
