module example.com/rabbitmq-composed

go 1.27.0

require github.com/skolldire/go-engine/messaging/rabbitmq v0.0.0

require github.com/rabbitmq/amqp091-go v1.16.0 // indirect

replace github.com/skolldire/go-engine/messaging/rabbitmq => ../../../../../messaging/rabbitmq
