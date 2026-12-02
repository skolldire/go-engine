# Migration

| Previous integration | Replacement |
| --- | --- |
| Direct SDK `AssumeRole` and manual credential caching | Call `sts.AssumeRole` once and pass the returned session to the service adapter. |
