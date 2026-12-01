module example.com/provider-telemetry-composed

go 1.27.4

replace github.com/skolldire/go-engine/engine/providers/telemetry => ../../../../../../engine/providers/telemetry

replace github.com/skolldire/go-engine/telemetry/otel => ../../../../../../telemetry/otel

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

require (
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
	github.com/skolldire/go-engine/engine/providers/telemetry v0.0.0
	github.com/skolldire/go-engine/telemetry/otel v0.0.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config
