# Amazon OpenSearch Service

Index Go documents and search an existing Amazon OpenSearch Service domain.

```go
orders, err := opensearch.New[Order](session, opensearch.Config{Endpoint: endpoint, Index: "orders"}, opensearch.Dependencies{})
if err != nil { return err }
if err := orders.Index(ctx, id, order); err != nil { return err }
hits, err := orders.Search(ctx, opensearch.Query{Text: "cafetera", Field: "sku", Terms: map[string]string{"status": "paid"}})
```

Use a text mapping for the match field and keyword mappings for exact terms.
Each hit contains the document ID and a decoded Go value. Search returns
the first page, with 20 results by default and a limit of 100.

Provision the domain and index separately. Use the domain's HTTPS data
endpoint and a session with access to it. The client signs requests with SigV4
and uses the session's credentials and timeout. Updating the same document ID
replaces its source. Changes become searchable after the index refresh.

For unit tests, use [`opensearchtest.Index`](opensearchtest/fake.go) and supply callbacks for the operations under test.
