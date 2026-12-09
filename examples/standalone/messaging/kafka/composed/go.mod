module example.com/kafka-composed

go 1.27.0

require github.com/skolldire/go-engine/messaging/kafka v0.1.2

require (
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.35 // indirect
	github.com/segmentio/kafka-go v0.4.51 // indirect
	golang.org/x/net v0.64.0 // indirect
)

replace github.com/skolldire/go-engine/messaging/kafka => ../../../../../messaging/kafka
