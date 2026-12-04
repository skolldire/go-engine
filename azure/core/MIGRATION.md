# Migrating to Azure Identity

| Existing composition | Equivalent with azure/core |
| --- | --- |
| A custom function that gets a Cognitive Services token | `session.TokenSource(azure.CognitiveServicesScope)` |
| An Azure OpenAI resource API key passed to `openai.Dependencies` | Pass the token source as `Credentials` and use bearer authentication |
| A hand-written request to an Azure managed identity endpoint | `azure.New` with `Mode: azure.ManagedIdentity` |
