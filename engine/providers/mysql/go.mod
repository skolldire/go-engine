module github.com/skolldire/go-engine/engine/providers/mysql

go 1.27.4

require (
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/database/atomic v0.0.0
	github.com/skolldire/go-engine/database/mysql v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/go-sql-driver/mysql v1.10.2 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
)

replace github.com/skolldire/go-engine/database/mysql => ../../../database/mysql

replace github.com/skolldire/go-engine/engine => ../../../engine

replace github.com/skolldire/go-engine/config => ../../../config

replace github.com/skolldire/go-engine/database/atomic => ../../../database/atomic
