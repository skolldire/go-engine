module example.com/outbox-postgres-composed

go 1.27.0

replace github.com/skolldire/go-engine/outbox/postgres => ../../../../../outbox/postgres

replace github.com/skolldire/go-engine/outbox => ../../../../../outbox

require github.com/skolldire/go-engine/outbox/postgres v0.1.0

require (
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/outbox v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
