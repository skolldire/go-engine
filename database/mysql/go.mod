module github.com/skolldire/go-engine/database/mysql

go 1.27.0

require (
	github.com/go-sql-driver/mysql v1.11.0
	github.com/skolldire/go-engine/database/atomic v0.1.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../atomic
