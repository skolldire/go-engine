module example.com/provider-grpcclient-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/grpcclient => ../../../../../../engine/providers/grpcclient

replace github.com/skolldire/go-engine/rpc/grpc => ../../../../../../rpc/grpc

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/grpcclient v0.1.1
	github.com/skolldire/go-engine/rpc/grpc v0.1.1
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261202194610-22e8acf14972 // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config
