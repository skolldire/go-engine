module example.com/outbox-mysql-composed

go 1.27.4

replace github.com/skolldire/go-engine/outbox/mysql => ../../../../../outbox/mysql

replace github.com/skolldire/go-engine/outbox => ../../../../../outbox

require github.com/skolldire/go-engine/outbox/mysql v0.0.0

require (
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	github.com/skolldire/go-engine/outbox v0.0.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
