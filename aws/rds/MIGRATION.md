# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed RDS token signing (no legacy go-engine adapter) | Use `rds.New` and call `Token` when opening a physical connection. |
