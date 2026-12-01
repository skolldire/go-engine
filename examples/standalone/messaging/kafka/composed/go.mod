module example.com/kafka-composed

go 1.27.4

require github.com/skolldire/go-engine/messaging/kafka v0.0.0

require (
	github.com/klauspost/compress v1.20.4 // indirect
	github.com/pierrec/lz4/v4 v4.1.33 // indirect
	github.com/segmentio/kafka-go v0.4.51 // indirect
)

replace github.com/skolldire/go-engine/messaging/kafka => ../../../../../messaging/kafka
