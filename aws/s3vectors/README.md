# Amazon S3 Vectors

Store embeddings and retrieve nearest neighbors with typed JSON metadata.

```go
cases, err := s3vectors.New[Case](session, s3vectors.Config{Bucket: bucket, Index: index, Dimension: 3}, s3vectors.Dependencies{})
if err != nil { return err }
if err := cases.Put(ctx, s3vectors.Vector[Case]{Key: id, Values: embedding, Metadata: supportCase}); err != nil { return err }
hits, err := cases.Query(ctx, s3vectors.Query{Values: queryVector, TopK: 5, Equals: map[string]string{"category": "billing"}})
```

Provision the vector bucket and index before use. Keep `Dimension` equal to
the index dimension. The application supplies the embeddings and defines a
metadata struct or map with JSON field names. `Put` replaces a vector by key.
`GetMetadata` reads metadata by vector key and returns `core.ErrNotFound`
when the key is missing. `Query` returns the service's ranking, distances,
and decoded metadata.
The default is 10 hits and the adapter limit is 100.

Filtering and returning metadata require GetVectors permission in addition to
QueryVectors. Raw exposes the SDK for administration.

For unit tests, use [`s3vectorstest.Index`](s3vectorstest/fake.go) and supply callbacks for the operations under test.
