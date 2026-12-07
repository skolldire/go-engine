module example.com/httpclient-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/client v0.1.0
	github.com/skolldire/go-engine/client/logging v0.1.0
	github.com/skolldire/go-engine/httpclient v0.1.0
	github.com/skolldire/go-engine/logging v0.1.0
	github.com/skolldire/go-engine/resilience v0.2.1
	github.com/skolldire/go-engine/retry v0.2.0
)

replace github.com/skolldire/go-engine/client => ../../../../client

replace github.com/skolldire/go-engine/client/logging => ../../../../client/logging

replace github.com/skolldire/go-engine/httpclient => ../../../../httpclient

replace github.com/skolldire/go-engine/logging => ../../../../logging

replace github.com/skolldire/go-engine/resilience => ../../../../resilience

replace github.com/skolldire/go-engine/retry => ../../../../retry
