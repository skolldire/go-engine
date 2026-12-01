module example.com/idempotency-mysql-composed

go 1.27.4

replace github.com/skolldire/go-engine/idempotency/mysql => ../../../../../idempotency/mysql

replace github.com/skolldire/go-engine/idempotency => ../../../../../idempotency

require github.com/skolldire/go-engine/idempotency/mysql v0.0.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	github.com/skolldire/go-engine/idempotency v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
