# Adopting llm/bedrock

| Existing AWS API | Neutral composition |
| --- | --- |
| `aws/bedrock.New` | Construct the AWS client as before and pass it to `llm/bedrock.New` |
| `aws/bedrock.ConverseJSON` | Use the adapted client with [llm.ConverseJSON](../MIGRATION.md) |

## v0.4.0

NewWithJSONSchema enables native output at construction. Keep New for forced tool choice. Select a compatible destination before switching strategies.

## v0.4.0

NewValidated adds opt-in capability checks. Converse preserves terminal causes through metadata classification. Throttling retains Retry-After from the SDK response.
Inspect wrapped causes with errors.Is or errors.As. A zero delay alone is insufficient evidence for immediate fallback. Existing constructors remain available.
