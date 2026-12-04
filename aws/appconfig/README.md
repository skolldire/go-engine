# AWS AppConfig

Load a deployed JSON document into a Go type and refresh it in place. Given an
`aws/core` session and a validator for your type:

```go
cfg := appconfig.DefaultConfig()
cfg.Application, cfg.Environment, cfg.Profile = "orders", "local", "approval-policy"
policy, err := appconfig.Open(ctx, session, cfg, appconfig.Dependencies[Policy]{Validate: validate})
```

After checking `err`, read the configuration with `policy.Current()` and run
`policy.Run(ctx)` under the application's cancellation context. `Current`
returns an owned copy. Open requires a valid initial deployment. Later invalid
JSON, unknown fields, validation errors and AWS polling failures preserve the
last valid value. `LastError` reports refresh failures without including
rejected configuration values. Polling follows the interval returned by AWS.

Grant the application's AWS identity `appconfig:StartConfigurationSession`
and `appconfig:GetLatestConfiguration` for the selected configuration.
Deployment and permissions are managed by the application operator.

See the [standalone examples](../../examples/standalone/aws/appconfig) and the
[builder example](../../examples/assembled-app). Run `make example-e2e` from
the repository root to exercise deployment and refresh with AWS Emulator.

## Behavior notes

- A configuration token is used once. When `GetLatestConfiguration` fails, including a failure whose outcome is unknown, the token is discarded and the next refresh starts a new session.

For unit tests, use [`appconfigtest.Config`](appconfigtest/fake.go) and supply callbacks for the operations under test.
