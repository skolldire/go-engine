# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed DynamoDB Streams SDK calls (no legacy go-engine adapter) | Use `dynamodbstreams.New` and `Consume` with a typed handler and checkpoint store. |
