module example.com/config-parameterstore-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/aws/parameterstore v0.1.0
	github.com/skolldire/go-engine/config v0.1.0
)

require github.com/go-viper/mapstructure/v2 v2.5.0 // indirect

replace github.com/skolldire/go-engine/config => ../../../../../config

replace github.com/skolldire/go-engine/aws/parameterstore => ../../../../../aws/parameterstore
