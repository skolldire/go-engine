module github.com/skolldire/go-engine/examples/standalone/engine/providers/aws/verifiedpermissions/minimal

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions => ../../../../../../../engine/providers/aws/verifiedpermissions

replace github.com/skolldire/go-engine/engine => ../../../../../../../engine

replace github.com/skolldire/go-engine/aws/verifiedpermissions => ../../../../../../../aws/verifiedpermissions

replace github.com/skolldire/go-engine/aws/core => ../../../../../../../aws/core

require github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions v0.1.2

require (
	github.com/aws/aws-sdk-go-v2 v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.27 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.8 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.27 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.44.4 // indirect
	github.com/aws/smithy-go v1.28.13 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/skolldire/go-engine/aws/core v0.1.2 // indirect
	github.com/skolldire/go-engine/aws/verifiedpermissions v0.1.2 // indirect
	github.com/skolldire/go-engine/config v0.1.0 // indirect
	github.com/skolldire/go-engine/engine v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../../config
