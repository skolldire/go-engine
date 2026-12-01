module example.com/inbox-postgres-composed

go 1.27.4

replace github.com/skolldire/go-engine/inbox/postgres => ../../../../../inbox/postgres

replace github.com/skolldire/go-engine/inbox => ../../../../../inbox

require github.com/skolldire/go-engine/inbox/postgres v0.0.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	github.com/skolldire/go-engine/inbox v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
