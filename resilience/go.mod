module github.com/skolldire/go-engine/resilience

go 1.27.0

require (
	github.com/skolldire/go-engine/client v0.1.0
	github.com/skolldire/go-engine/retry v0.2.0
)

replace github.com/skolldire/go-engine/client => ../client

replace github.com/skolldire/go-engine/retry => ../retry
