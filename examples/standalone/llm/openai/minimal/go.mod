module example.com/llm-openai-minimal

go 1.27.0

require github.com/skolldire/go-engine/llm/openai v0.2.2

require (
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/skolldire/go-engine/llm v0.2.2 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/llm/openai => ../../../../../llm/openai

replace github.com/skolldire/go-engine/llm => ../../../../../llm
