module example.com/client-logging-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/client v0.1.0
	github.com/skolldire/go-engine/client/logging v0.1.0
)

replace github.com/skolldire/go-engine/client => ../../../../../client

replace github.com/skolldire/go-engine/client/logging => ../../../../../client/logging
