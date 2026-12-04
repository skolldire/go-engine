module example.com/outbox-sqlite-minimal

go 1.27.0

require github.com/skolldire/go-engine/outbox/sqlite v0.1.0

require (
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/outbox v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/outbox/sqlite => ../../../../../outbox/sqlite

replace github.com/skolldire/go-engine/outbox => ../../../../../outbox

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
