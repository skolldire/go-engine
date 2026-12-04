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

## Conditional actions and sort-key ranges

`Transact` applies a mix of puts, attribute updates, numeric additions and
deletes to the selected table. Supply the key separately from the attributes.
Use `errors.As` with `*TransactionError` to inspect zero-based failed action
indices. The error also matches `ErrConditionFailed`. A transaction accepts
at most 100 distinct item keys. Preflight bounds the submitted data, while
DynamoDB checks the final aggregate size, including existing update targets.

`QueryPageWithSort` supports the comparison operators, inclusive
`SortBetween`, and `SortBeginsWith`. The selected table or index must have a
sort key. Use one sort condition per query and reuse the same condition,
partition, index and page options when passing a cursor back. `QueryPage`
continues to accept `SortPrefix`.

`tabletest.Store` implements paged querying and atomic conditional writes.
Its cursor is local to the fake and its index view is immediately consistent.
