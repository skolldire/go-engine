# AWS KMS

Encrypt small values with a symmetric key identified by an alias.

```go
key, err := kms.New(session, kms.Config{Alias: "alias/order-notes"})
scope := map[string]string{"purpose": "order-note", "order_id": "42"}
ciphertext, err := key.Encrypt(ctx, []byte(note), scope)
plaintext, err := key.Decrypt(ctx, ciphertext, scope)
```

Check each error before proceeding. Store the ciphertext as bytes. Direct
encryption supports values up to 4096 bytes. Encryption context is authenticated
metadata and may be visible in AWS logs. Use stable, non-secret identifiers.
Decryption requires the same values and the same underlying key. Both calls
use the configured alias. Keep it associated with that key while its ciphertext
is in use, or re-encrypt before repointing the alias.

Provision the key and alias separately and grant the application's identity
`kms:Encrypt` and `kms:Decrypt` for the key. The
[builder example](../../examples/assembled-app) stores and retrieves the
encrypted note in SQLite and verifies context binding with AWS Emulator.

For unit tests, use [`kmstest.Cipher`](kmstest/fake.go) and supply callbacks for the operations under test.
