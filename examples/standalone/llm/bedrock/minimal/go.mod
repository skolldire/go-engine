module example.com/llm-bedrock-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/aws/bedrock v0.3.0
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/llm/bedrock v0.3.0
)

require (
	github.com/aws/aws-sdk-go-v2 v1.51.1 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.34.2 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.22.2 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.19 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.66.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.31 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.2 // indirect
	github.com/aws/smithy-go v1.31.2 // indirect
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/skolldire/go-engine/llm v0.3.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/skolldire/go-engine/llm/bedrock => ../../../../../llm/bedrock

replace github.com/skolldire/go-engine/aws/core => ../../../../../aws/core

replace github.com/skolldire/go-engine/aws/bedrock => ../../../../../aws/bedrock

replace github.com/skolldire/go-engine/llm => ../../../../../llm
