module example.com/provider-elasticache-minimal

go 1.27.0

require github.com/skolldire/go-engine/engine/providers/aws/elasticache v0.1.3

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticache v1.66.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/skolldire/go-engine/aws/core v0.1.3 // indirect
	github.com/skolldire/go-engine/aws/elasticache v0.1.3 // indirect
	github.com/skolldire/go-engine/config v0.1.0 // indirect
	github.com/skolldire/go-engine/database/redis/native v0.1.2 // indirect
	github.com/skolldire/go-engine/engine v0.1.0 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/skolldire/go-engine/aws/core => ../../../../../../../aws/core

replace github.com/skolldire/go-engine/aws/elasticache => ../../../../../../../aws/elasticache

replace github.com/skolldire/go-engine/config => ../../../../../../../config

replace github.com/skolldire/go-engine/database/redis/native => ../../../../../../../database/redis/native

replace github.com/skolldire/go-engine/engine => ../../../../../../../engine

replace github.com/skolldire/go-engine/engine/providers/aws/elasticache => ../../../../../../../engine/providers/aws/elasticache
