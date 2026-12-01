# aws/auth

```go
client, err := auth.New(session, auth.Config{Pool: "customers", App: "web"}, auth.Dependencies{})
if err != nil { return err }
result, err := client.SignIn(ctx, username, password)
```

Configure a public Cognito app client without a secret and allow username/password auth for it. Grant the runtime identity read access to discover the named pool and app client. Treat tokens, sessions and TOTP enrollment secrets as credentials. Inject a trusted verifier for ValidateToken and give Cognito a secured transport outside local fixtures.

Use `authtest` to exercise the port without AWS.

## Integration with AWS Emulator

Start [AWS Emulator](https://docs.aws.amazon.com/emulator/latest/userguide/getting-started.html)
and run from this module. Use the credentials and CA for that emulator instance.

```sh
GOWORK=off AWS_PROFILE=default AWS_CONFIG_FILE=/dev/null AWS_EC2_METADATA_DISABLED=true \
  AWS_SHARED_CREDENTIALS_FILE="$HOME/.aws/emulator/9297/emulator_credentials" \
  AWS_CA_BUNDLE="$HOME/.aws/emulator/9297/ca.pem" \
  GO_ENGINE_AWS_EMULATOR_ENDPOINT=https://127.0.0.1:9297 \
  go test -race -count=3 -run '^TestCognitoIntegration$'
```

Use a shell without AWS access-key or session-token environment variables
so the SDK reads the emulator credentials file. The integration provisions a
temporary pool and app, signs up a user, confirms the account administratively,
tests correct and incorrect passwords, and refreshes the returned tokens.
The protocol fixture separately covers the public confirmation call and TOTP
enrollment and challenge handling. AWS Emulator tracks TOTP fidelity in
[issue #71](https://github.com/aws/aws-emulator/issues/71).
