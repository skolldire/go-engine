# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/database/dynamo.Config` | Construct `table.New` with a shared session and inject its port. |
| `aws/pkg/database/dynamo.DefaultItemNotFoundMsg` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DefaultMaxBatchItems` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DefaultQueryLimit` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DefaultTimeout` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.BatchGetItem` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.BatchWriteItem` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.CreateCompositeKey` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.CreateKeyAttribute` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.DeleteItem` | Use `table.Delete` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.DeleteItemByKey` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.GetItem` | Use `table.Get` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.GetItemTyped` | Use `table.Get` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.PutItem` | Use `table.Put` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.PutItemTyped` | Use `table.Put` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.Query` | Use `table.Query` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.QueryTyped` | Use `table.Query` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.Scan` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.ScanTyped` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.TableName` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.DynamoClient.TransactWriteItems` | Use `table.Transaction` through the Go port. |
| `aws/pkg/database/dynamo.DynamoClient.UpdateItem` | Use `table.Update` through the Go port. |
| `aws/pkg/database/dynamo.ErrBatchSizeExceed` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.ErrInvalidKey` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.ErrItemNotFound` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.ErrMarshal` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.ErrUnmarshal` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `aws/pkg/database/dynamo.NewClient` | Construct `table.New` with a shared session and inject its port. |
| `aws/pkg/database/dynamo.Service` | Construct `table.New` with a shared session and inject its port. |
| `aws/pkg/database/dynamo/mock.NewService` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.BatchGetItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.BatchWriteItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.DeleteItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.GetItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.PutItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.Query` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.Scan` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.TransactWriteItems` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/database/dynamo/mock.Service.UpdateItem` | Use `tabletest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |

## v0.3.0

Use `Transact` when one transaction needs mixed map-based updates, numeric
increments and deletes. Typed put/delete transactions remain available.
Use `QueryPageWithSort` for explicit range conditions. Existing prefix
queries continue to use `QueryPage`.
