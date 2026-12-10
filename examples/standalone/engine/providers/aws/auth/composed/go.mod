module example.com/provider-auth-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/aws/auth => ../../../../../../../engine/providers/aws/auth

replace github.com/skolldire/go-engine/aws/core => ../../../../../../../aws/core

replace github.com/skolldire/go-engine/aws/auth => ../../../../../../../aws/auth

replace github.com/skolldire/go-engine/engine => ../../../../../../../engine

replace github.com/skolldire/go-engine/config => ../../../../../../../config

require (
	github.com/skolldire/go-engine/aws/auth v0.1.3
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/aws/auth v0.1.3
)

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider v1.80.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/skolldire/go-engine/auth/jwt v0.1.1 // indirect
)

replace github.com/skolldire/go-engine/auth/jwt => ../../../../../../../auth/jwt
