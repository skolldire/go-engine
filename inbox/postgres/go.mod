module github.com/skolldire/go-engine/inbox/postgres

go 1.27.0

require (
	github.com/skolldire/go-engine/database/atomic v0.1.0
	github.com/skolldire/go-engine/inbox v0.1.0
)

replace github.com/skolldire/go-engine/database/atomic => ../../database/atomic

replace github.com/skolldire/go-engine/inbox => ..
