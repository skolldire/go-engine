# Vector store port

Compose an embedding generator with a Store. Put and Delete use stable keys. Query returns ascending cosine distance with exact string metadata filters. The limit defaults to 10 and is bounded at 100.

## Isolating vector spaces

```go
scoped, err := vector.WithNamespace(store, immutableSpaceID)
if err != nil { return err }
return scoped.Put(ctx, entry)
```

Use an opaque, non-secret ID distinguishing the authorized scope, model
revision, preprocessing, normalization, dimension and corpus generation.
The decorator length-prefixes the namespace in physical keys and adds
`go_engine_namespace` to metadata and query filters before ranking. It
rejects attempts to set that field and returns ErrNamespaceMismatch if a
hit crosses the namespace boundary. It consumes one metadata field and
part of the 1024-byte key budget. Backends must return filterable metadata.

Use a dedicated store where all writes go through the decorator. It cannot
protect against callers with direct backend access. Each index must have
the right dimension and metric. For incompatible dimensions provision
another index. Backfill a separate generation, verify coverage, replay
deletions and switch the encoder and reader together. Roll back only to a
generation that still reflects current permissions and removals.
