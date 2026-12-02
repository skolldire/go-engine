# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed KMS calls (no legacy go-engine adapter) | Use `kms.New` with a key alias and call `Encrypt` and `Decrypt` with the matching context. |
