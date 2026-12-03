module github.com/skolldire/go-engine/engine/providers/kafka

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
	github.com/skolldire/go-engine/messaging/kafka v0.0.0
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/klauspost/compress v1.20.4 // indirect
	github.com/pierrec/lz4/v4 v4.1.33 // indirect
	github.com/segmentio/kafka-go v0.4.51 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../config

replace github.com/skolldire/go-engine/engine => ../..

replace github.com/skolldire/go-engine/messaging/kafka => ../../../messaging/kafka
