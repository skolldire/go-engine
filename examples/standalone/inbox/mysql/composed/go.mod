module example.com/inbox-mysql-composed

go 1.27.0

replace github.com/skolldire/go-engine/inbox/mysql => ../../../../../inbox/mysql

replace github.com/skolldire/go-engine/inbox => ../../../../../inbox

require github.com/skolldire/go-engine/inbox/mysql v0.1.0

require (
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/inbox v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic
