module example.com/llm-otel-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/llm v0.2.0
	github.com/skolldire/go-engine/llm/otel v0.1.0
	go.opentelemetry.io/otel/trace v1.48.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/llm/otel => ../../../../../llm/otel

replace github.com/skolldire/go-engine/llm => ../../../../../llm
