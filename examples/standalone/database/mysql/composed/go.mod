module example.com/l11-mysql-composed

go 1.27.0

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/go-sql-driver/mysql v1.10.2 // indirect
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/database/mysql => ../../../../../database/mysql

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic

require (
	github.com/skolldire/go-engine/database/mysql v0.0.0
	github.com/skolldire/go-engine/health v0.0.0
)

replace github.com/skolldire/go-engine/health => ../../../../../health
