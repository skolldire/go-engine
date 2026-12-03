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
