module github.com/skolldire/go-engine/outbox/postgres

go 1.27.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0
	github.com/skolldire/go-engine/outbox v0.0.0
)

replace github.com/skolldire/go-engine/database/atomic => ../../database/atomic

replace github.com/skolldire/go-engine/outbox => ..
