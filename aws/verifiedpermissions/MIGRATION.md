# Migration

| Previous integration | Replacement |
| --- | --- |
| Direct SDK `IsAuthorized` | Use `Client.IsAuthorized` with a Go `Request`, and require `Allow` with no error before proceeding. |
