module github.com/skolldire/go-engine/examples/document-ai

go 1.27.0

require (
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.76.2
	github.com/aws/aws-sdk-go-v2/service/s3 v1.119.2
	github.com/aws/aws-sdk-go-v2/service/sqs v1.55.2
	github.com/skolldire/go-engine/aws/bedrock v0.3.0
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/aws/durable v0.2.3
	github.com/skolldire/go-engine/aws/queue v0.2.3
	github.com/skolldire/go-engine/aws/storage v0.5.1
	github.com/skolldire/go-engine/aws/table v0.3.3
	github.com/skolldire/go-engine/aws/textract v0.2.3
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/config/yaml v0.1.0
	github.com/skolldire/go-engine/llm v0.4.0
	github.com/skolldire/go-engine/llm/bedrock v0.4.0
	github.com/skolldire/go-engine/llm/openai v0.2.4
	github.com/skolldire/go-engine/outbox v0.1.0
)

require (
	github.com/aws/aws-sdk-go-v2 v1.51.1 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.34.2 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.22.2 // indirect
	github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue v1.21.32 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.66.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/dynamodbstreams v1.50.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.31 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.20 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.21.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/textract v1.53.2 // indirect
	github.com/aws/smithy-go v1.31.2 // indirect
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/skolldire/go-engine/aws/bedrock => ../../aws/bedrock

replace github.com/skolldire/go-engine/aws/core => ../../aws/core

replace github.com/skolldire/go-engine/aws/durable => ../../aws/durable

replace github.com/skolldire/go-engine/aws/queue => ../../aws/queue

replace github.com/skolldire/go-engine/aws/storage => ../../aws/storage

replace github.com/skolldire/go-engine/aws/table => ../../aws/table

replace github.com/skolldire/go-engine/aws/textract => ../../aws/textract

replace github.com/skolldire/go-engine/config => ../../config

replace github.com/skolldire/go-engine/config/yaml => ../../config/yaml

replace github.com/skolldire/go-engine/llm => ../../llm

replace github.com/skolldire/go-engine/llm/bedrock => ../../llm/bedrock

replace github.com/skolldire/go-engine/llm/openai => ../../llm/openai

replace github.com/skolldire/go-engine/outbox => ../../outbox
