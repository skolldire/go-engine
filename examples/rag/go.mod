module github.com/skolldire/go-engine/examples/rag

go 1.27.0

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1
	github.com/aws/aws-sdk-go-v2/service/s3vectors v1.18.4
	github.com/jackc/pgx/v5 v5.13.0
	github.com/skolldire/go-engine/aws/bedrock v0.2.3
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/aws/s3vectors v0.2.3
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/config/yaml v0.1.0
	github.com/skolldire/go-engine/llm v0.2.2
	github.com/skolldire/go-engine/llm/bedrock v0.2.3
	github.com/skolldire/go-engine/llm/openai v0.2.2
	github.com/skolldire/go-engine/vector v0.1.0
	github.com/skolldire/go-engine/vector/pgvector v0.1.0
	github.com/skolldire/go-engine/vector/s3 v0.1.3
)

require (
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.64.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.9.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/aws/bedrock => ../../aws/bedrock

replace github.com/skolldire/go-engine/aws/core => ../../aws/core

replace github.com/skolldire/go-engine/aws/s3vectors => ../../aws/s3vectors

replace github.com/skolldire/go-engine/config => ../../config

replace github.com/skolldire/go-engine/config/yaml => ../../config/yaml

replace github.com/skolldire/go-engine/llm => ../../llm

replace github.com/skolldire/go-engine/llm/bedrock => ../../llm/bedrock

replace github.com/skolldire/go-engine/llm/openai => ../../llm/openai

replace github.com/skolldire/go-engine/vector => ../../vector

replace github.com/skolldire/go-engine/vector/s3 => ../../vector/s3

replace github.com/skolldire/go-engine/vector/pgvector => ../../vector/pgvector
