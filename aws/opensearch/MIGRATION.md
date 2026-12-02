# Migration

| Previous integration | Replacement |
| --- | --- |
| Manually signed document writes | Construct a typed client and call `Index(ctx, id, document)`. |
| Manually assembled text and term queries | Call `Search(ctx, Query{Text, Field, Terms})` with the desired fields and values. |
