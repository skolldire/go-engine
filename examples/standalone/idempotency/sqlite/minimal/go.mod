module example.com/idempotency-sqlite-minimal

go 1.27.0

require github.com/skolldire/go-engine/idempotency/sqlite v0.0.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	github.com/skolldire/go-engine/idempotency v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/idempotency/sqlite => ../../../../../idempotency/sqlite

replace github.com/skolldire/go-engine/idempotency => ../../../../../idempotency

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
