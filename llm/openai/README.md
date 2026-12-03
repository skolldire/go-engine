# llm/openai

OpenAI-compatible Chat Completions adapter for [llm](../README.md). It uses Go's
HTTP client and takes endpoint, model or deployment, and credentials at assembly.

```go
cfg := openai.DefaultConfig()
cfg.Model = deployment
cfg.Endpoint = endpoint
provider, err := openai.New(cfg, openai.Dependencies{Credentials: tokenSource})
```

Inject `provider` into the application and call `llm.ConverseJSON`.
Set `Endpoint` to the complete Chat Completions URL, including the API version
query parameter when your endpoint requires one.

| Service | Endpoint | Credentials |
| --- | --- | --- |
| OpenAI | `https://api.openai.com/v1/chat/completions` | API key as bearer token |
| Azure OpenAI | `https://RESOURCE.openai.azure.com/openai/v1/chat/completions` | Entra token as bearer, or API key with `APIKeyHeader: true`. Use the deployment name for `Model`. |
| Ollama on your machine | `http://127.0.0.1:11434/v1/chat/completions` | Omit the credentials callback. Set `Model` to an installed model. |

The callback runs for each request, so applications can supply a renewing token.
Credentials require HTTPS. Redirects are returned as HTTP errors. Use a trusted
endpoint because it receives the prompt and the response schema. The adapter
uses a 30-second default timeout and limits the response envelope to 1 MiB.

Select a model supporting `response_format: json_schema`. Set `JSONMode: true`
for an endpoint that supports `json_object` instead. JSON mode includes the
schema in the system instruction. In both modes, `llm.ConverseJSON` decodes and
validates the result locally. HTTP errors expose their code through
`*openai.StatusError`. Refusals, truncated completions and missing outputs
return `llm.ErrInvalidResponse`.

See the [minimal](../../examples/standalone/llm/openai/minimal) and
[composed](../../examples/standalone/llm/openai/composed) examples.
[OpenAI Chat Completions](https://developers.openai.com/api/reference/resources/chat) ·
[Azure OpenAI Chat](https://learn.microsoft.com/en-us/azure/foundry/openai/latest) ·
[Ollama compatibility](https://docs.ollama.com/api/openai-compatibility).
