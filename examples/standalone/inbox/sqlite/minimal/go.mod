module example.com/inbox-sqlite-minimal

go 1.27.4

require github.com/skolldire/go-engine/inbox/sqlite v0.0.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	github.com/skolldire/go-engine/inbox v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/inbox/sqlite => ../../../../../inbox/sqlite

replace github.com/skolldire/go-engine/inbox => ../../../../../inbox

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
