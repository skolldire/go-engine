module example.com/idempotency-postgres-composed

go 1.27.0

replace github.com/skolldire/go-engine/idempotency/postgres => ../../../../../idempotency/postgres

replace github.com/skolldire/go-engine/idempotency => ../../../../../idempotency

require github.com/skolldire/go-engine/idempotency/postgres v0.1.0

require (
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/idempotency v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
