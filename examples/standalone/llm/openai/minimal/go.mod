module example.com/llm-openai-minimal

go 1.27.0

require github.com/skolldire/go-engine/llm/openai v0.0.0

require github.com/skolldire/go-engine/llm v0.0.0 // indirect

replace github.com/skolldire/go-engine/llm/openai => ../../../../../llm/openai

replace github.com/skolldire/go-engine/llm => ../../../../../llm
