module github.com/skolldire/go-engine/engine/providers/kafka

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/messaging/kafka v0.1.2
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.35 // indirect
	github.com/segmentio/kafka-go v0.4.51 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/xdg-go/scram v1.4.0 // indirect
	github.com/xdg-go/stringprep v1.0.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../config

replace github.com/skolldire/go-engine/engine => ../..

replace github.com/skolldire/go-engine/messaging/kafka => ../../../messaging/kafka
