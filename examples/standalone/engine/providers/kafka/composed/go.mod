module example.com/engine-provider-kafka-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/kafka v0.1.2
	github.com/skolldire/go-engine/messaging/kafka v0.1.2
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.35 // indirect
	github.com/segmentio/kafka-go v0.4.51 // indirect
	golang.org/x/net v0.64.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

replace github.com/skolldire/go-engine/engine/providers/kafka => ../../../../../../engine/providers/kafka

replace github.com/skolldire/go-engine/messaging/kafka => ../../../../../../messaging/kafka
