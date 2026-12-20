# Adopting llm/bedrock

| Existing AWS API | Neutral composition |
| --- | --- |
| `aws/bedrock.New` | Construct the AWS client as before and pass it to `llm/bedrock.New` |
| `aws/bedrock.ConverseJSON` | Use the adapted client with [llm.ConverseJSON](../MIGRATION.md) |

## Unreleased

NewWithJSONSchema enables native output at construction. Keep New for forced tool choice. Select a compatible destination before switching strategies.
