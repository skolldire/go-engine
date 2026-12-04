module github.com/skolldire/go-engine/presets/httpapi

go 1.27.0

require (
	github.com/skolldire/go-engine/router v0.1.0
	github.com/skolldire/go-engine/router/operations v0.1.0
)

require github.com/skolldire/go-engine/health v0.1.0 // indirect

replace github.com/skolldire/go-engine/router => ../../router

replace github.com/skolldire/go-engine/router/operations => ../../router/operations

replace github.com/skolldire/go-engine/health => ../../health
