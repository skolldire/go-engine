module github.com/skolldire/go-engine/examples/standalone/engine/providers/aws/verifiedpermissions/minimal

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions => ../../../../../../../engine/providers/aws/verifiedpermissions

replace github.com/skolldire/go-engine/engine => ../../../../../../../engine

replace github.com/skolldire/go-engine/aws/verifiedpermissions => ../../../../../../../aws/verifiedpermissions

replace github.com/skolldire/go-engine/aws/core => ../../../../../../../aws/core

require github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions v0.1.0

require (
	github.com/aws/aws-sdk-go-v2 v1.48.0 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.18 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.0 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.9 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.25 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.13.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.43.2 // indirect
	github.com/aws/smithy-go v1.28.9 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/skolldire/go-engine/aws/core v0.1.0 // indirect
	github.com/skolldire/go-engine/aws/verifiedpermissions v0.1.0 // indirect
	github.com/skolldire/go-engine/config v0.1.0 // indirect
	github.com/skolldire/go-engine/engine v0.1.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../../config
