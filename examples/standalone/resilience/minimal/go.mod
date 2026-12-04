module example.com/resilience-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/resilience v0.1.0
	github.com/skolldire/go-engine/retry v0.1.0
)

require github.com/skolldire/go-engine/client v0.1.0 // indirect

replace github.com/skolldire/go-engine/resilience => ../../../../resilience

replace github.com/skolldire/go-engine/client => ../../../../client

replace github.com/skolldire/go-engine/retry => ../../../../retry
