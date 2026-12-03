module github.com/skolldire/go-engine/harness/messaging-trace

go 1.27.0

require (
	github.com/rabbitmq/amqp091-go v1.16.0
	github.com/segmentio/kafka-go v0.4.51
	github.com/skolldire/go-engine/messaging/kafka v0.0.0
	github.com/skolldire/go-engine/messaging/rabbitmq v0.0.0
	github.com/skolldire/go-engine/telemetry/otel v0.0.0
	go.opentelemetry.io/otel v1.47.0
	go.opentelemetry.io/otel/sdk v1.47.0
	go.opentelemetry.io/otel/trace v1.47.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/klauspost/compress v1.20.4 // indirect
	github.com/pierrec/lz4/v4 v4.1.33 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.47.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/skolldire/go-engine/messaging/kafka => ../../messaging/kafka

replace github.com/skolldire/go-engine/messaging/rabbitmq => ../../messaging/rabbitmq

replace github.com/skolldire/go-engine/telemetry/otel => ../../telemetry/otel
