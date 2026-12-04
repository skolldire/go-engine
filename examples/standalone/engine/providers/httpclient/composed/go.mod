module example.com/provider-httpclient-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/httpclient => ../../../../../../engine/providers/httpclient

replace github.com/skolldire/go-engine/httpclient => ../../../../../../httpclient

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/httpclient v0.1.0
	github.com/skolldire/go-engine/httpclient v0.1.0
)

require github.com/go-viper/mapstructure/v2 v2.5.0 // indirect

replace github.com/skolldire/go-engine/config => ../../../../../../config
