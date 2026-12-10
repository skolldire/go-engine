module example.com/llm-otel-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/llm v0.2.2
	github.com/skolldire/go-engine/llm/otel v0.1.2
	go.opentelemetry.io/otel/trace v1.48.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/llm/otel => ../../../../../llm/otel

replace github.com/skolldire/go-engine/llm => ../../../../../llm
