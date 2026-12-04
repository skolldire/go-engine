# aws/table

```go
table, err := table.New[Order](session, table.Config{Name: "orders"}, table.Dependencies{})
if err != nil { return err }
err = table.Put(ctx, Order{ID: "42", Item: "book"})
```

Tag an exported item field with `dynamo:"pk"`, and optionally a sort-key field with `dynamo:"sk"`. Use field names as DynamoDB attributes or customize them with `dynamodbav`. Query is lazy. Transaction atomically puts and deletes items in the selected table.

Use `tabletest` to exercise the port without AWS.

`QueryPage` reads one page and accepts a named secondary index and its key
attributes. Pass its opaque cursor back with the same key, index and
options. Cursors detect incompatible queries and are not authorization
tokens. `TransactionConditional` atomically applies puts or deletes with
optional equality or absence checks. A failed precondition returns
`ErrConditionFailed`, and an explicit client token makes retries of an
identical transaction idempotent within DynamoDB's window.
