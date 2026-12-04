module example.com/engine-provider-rabbitmq-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/rabbitmq v0.1.0
	github.com/skolldire/go-engine/messaging/rabbitmq v0.1.0
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/rabbitmq/amqp091-go v1.16.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

replace github.com/skolldire/go-engine/engine/providers/rabbitmq => ../../../../../../engine/providers/rabbitmq

replace github.com/skolldire/go-engine/messaging/rabbitmq => ../../../../../../messaging/rabbitmq
