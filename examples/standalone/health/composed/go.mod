module example.com/health-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/health v0.1.0
	github.com/skolldire/go-engine/logging v0.1.0
)

replace github.com/skolldire/go-engine/health => ../../../../health

replace github.com/skolldire/go-engine/logging => ../../../../logging
