module example.com/azure-core-composed

go 1.27.0

require (
	github.com/skolldire/go-engine/azure/core v0.1.0
	github.com/skolldire/go-engine/llm v0.2.0
	github.com/skolldire/go-engine/llm/openai v0.2.0
)

require (
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.23.3 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.0 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	golang.org/x/crypto v0.55.0 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/skolldire/go-engine/azure/core => ../../../../../azure/core

replace github.com/skolldire/go-engine/llm => ../../../../../llm

replace github.com/skolldire/go-engine/llm/openai => ../../../../../llm/openai
