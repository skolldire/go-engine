# Migration

| Previous integration | Replacement |
| --- | --- |
| SDK `PutVectors` for one vector | Call `Put` with a key, the embedding, and typed metadata. |
| SDK `QueryVectors` for nearest neighbors | Call `Query` with the embedding, limit, and optional string equality filters. |
