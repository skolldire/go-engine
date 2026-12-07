module example.com/client-logging-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/circuitbreaker v0.1.0
	github.com/skolldire/go-engine/client v0.1.0
	github.com/skolldire/go-engine/client/logging v0.1.0
	github.com/skolldire/go-engine/concurrency v0.1.0
	github.com/skolldire/go-engine/logging v0.1.0
	github.com/skolldire/go-engine/ratelimit v0.1.0
	github.com/skolldire/go-engine/resilience v0.2.1
	github.com/skolldire/go-engine/retry v0.2.0
)

replace github.com/skolldire/go-engine/client => ../../../../../client

replace github.com/skolldire/go-engine/client/logging => ../../../../../client/logging

replace github.com/skolldire/go-engine/logging => ../../../../../logging

replace github.com/skolldire/go-engine/resilience => ../../../../../resilience

replace github.com/skolldire/go-engine/retry => ../../../../../retry

replace github.com/skolldire/go-engine/circuitbreaker => ../../../../../circuitbreaker

replace github.com/skolldire/go-engine/concurrency => ../../../../../concurrency

replace github.com/skolldire/go-engine/ratelimit => ../../../../../ratelimit
