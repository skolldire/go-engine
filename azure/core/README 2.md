# azure/core

Azure credential setup for Go applications. Reuse one session per identity
profile. The Azure Identity SDK handles acquisition, concurrent cache access,
and renewal. Token sources return errors through the caller's context and use
the configured acquisition timeout.

```go
cfg := azure.DefaultConfig()
cfg.Mode = azure.ManagedIdentity // optional production selection
session, err := azure.New(cfg, azure.Dependencies{})
if err != nil {
    return err
}
tokens, err := session.TokenSource(azure.CognitiveServicesScope)
```

The default mode uses `DefaultAzureCredential`. Azure Identity selects from
the credentials available to the process, such as workload identity, managed
identity or a local Azure CLI login. Select `managed_identity` to use only
managed identity. Leave `ClientID` empty for the host's system-assigned identity
or set it to the client ID of a user-assigned identity.
[Azure Identity for Go](https://pkg.go.dev/github.com/Azure/azure-sdk-for-go/sdk/azidentity).

Inject the bound token source into `openai.Dependencies{Credentials: tokens}`
and keep `APIKeyHeader` false. The adapter calls the source on every request
and sends the result as an HTTPS bearer token. Use the Azure OpenAI deployment
name as the model. The identity needs permission to call the target resource.
[Entra ID authentication for Azure OpenAI](https://learn.microsoft.com/azure/foundry/foundry-models/how-to/configure-entra-id).

Use `Raw()` when an Azure SDK client accepts a native `azcore.TokenCredential`.
Use `errors.Is` to check authentication, throttling and endpoint availability.
The original SDK error can be inspected with `errors.As`.

See the [minimal example](../../examples/standalone/azure/core/minimal) and the
[OpenAI composition](../../examples/standalone/azure/core/composed). The latter
includes a local TLS test that verifies renewal without an Azure account.
