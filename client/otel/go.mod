module github.com/skolldire/go-engine/client/otel

go 1.27.0

require (
	github.com/skolldire/go-engine/client v0.1.0
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/metric v1.48.0
	go.opentelemetry.io/otel/trace v1.48.0
)

require github.com/cespare/xxhash/v2 v2.3.0 // indirect

replace github.com/skolldire/go-engine/client => ..
