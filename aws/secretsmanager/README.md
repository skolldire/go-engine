# AWS Secrets Manager

Use a shared AWS session to construct the text secret reader. The client can
also serve as a configuration resolver without importing the configuration
module.

```go
reader, err := secretsmanager.New(session, secretsmanager.Config{Prefix: "orders/"}, secretsmanager.Dependencies{})
// Handle err, then set config.Dependencies.Resolver to reader.
```

```yaml
database:
  password: "${secret:orders/database-password}"
api:
  token: "${secret:orders/api-token}"
```

Use a text secret for each scalar value. The resolver reads the current
version and preserves its text literally, including any placeholder syntax.
An invalid reference or failed lookup aborts configuration loading. Core
errors support `errors.Is` without including the secret value in their
messages. The application holds the resolved value in memory and should avoid
logging or serializing the resulting configuration snapshot.

Grant the runtime identity `secretsmanager:GetSecretValue` on the required
secrets. Keep bootstrap AWS credentials in the standard SDK credential chain.
The configuration loader resolves secrets at startup. Reload or restart to
apply a rotated value.

Run `make aws-emulator-test` from the repository root for the integration
suite. The builder example also verifies authentication with a resolved
Redis password.

Inject `secretsmanagertest.New` in tests that consume the `Get` contract.
The fake copies the supplied secrets and performs no AWS calls.

## Create a secret once

Call `CreateImmutable(ctx, name, value, token) (string, error)` to store an
immutable text value under a new name. Pick the name in your application
and reuse the same opaque token for retries. A UUID works as a token.
The returned reference is the name, which works with `Get` and the resolver.

```go
ref, err := reader.CreateImmutable(ctx, "orders/webhook-key-v2", signingKey, requestToken)
if err != nil {
	return err
}
key, err := reader.Get(ctx, ref)
// Use key to sign the webhook after handling err.
```

- If the name exists with identical current text, creation returns the same
  reference, including after a lost response. If the read is temporarily
  unavailable, retry with the same inputs.
- A different current value, including binary data, returns
  `ErrSecretConflict` through `errors.Is`.
- Invalid names, prefix violations, empty values, and invalid tokens return
  `core.ErrInvalidInput`. Use valid UTF-8 text up to 65,536 bytes and a token
  of 32 to 64 characters. Use opaque identifiers for names and tokens.

Grant `secretsmanager:CreateSecret` and `secretsmanager:GetSecretValue` on the
intended namespace. AWS uses its managed Secrets Manager key for new secrets
created by this method. Reading an existing secret encrypted with a
customer-managed key also requires `kms:Decrypt`. Preserve the immutable
naming contract by limiting who can update or delete secrets in this
namespace. Use a fresh name for each certificate, webhook key, or other
rotation. Keep values out of application logs and configuration dumps.
