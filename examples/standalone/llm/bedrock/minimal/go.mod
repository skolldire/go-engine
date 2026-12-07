module example.com/llm-bedrock-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/aws/bedrock v0.2.0
	github.com/skolldire/go-engine/aws/core v0.1.0
	github.com/skolldire/go-engine/llm/bedrock v0.2.0
)

require (
	github.com/aws/aws-sdk-go-v2 v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.29 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.26 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.7 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.64.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.27 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.54.0 // indirect
	github.com/aws/smithy-go v1.28.13 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/skolldire/go-engine/llm v0.2.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/llm/bedrock => ../../../../../llm/bedrock

replace github.com/skolldire/go-engine/aws/core => ../../../../../aws/core

replace github.com/skolldire/go-engine/aws/bedrock => ../../../../../aws/bedrock

replace github.com/skolldire/go-engine/llm => ../../../../../llm
