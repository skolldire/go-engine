# Parameter Store configuration source

Decorate a local configuration source with the fields your app accepts from
AWS Systems Manager Parameter Store.

```go
source, err := parameterstore.Decorate(local, parameterstore.Config{Bindings: map[string]string{
    "app.queue": "/orders/production/queue-name",
}}, parameterstore.Dependencies{Store: awsParameterClient})
```

Here `awsParameterClient` is an `aws/secrets` client. Build it with your AWS
bootstrap settings, handle the constructor error, then pass
`[]config.Source{source}` to the loader. The decorator loads the local source
and applies only the explicitly bound fields. For source lists, construct a
remote-only source with `parameterstore.New` and place it after the local source.
Bindings map to string values. The source preserves strings literally,
reads each distinct parameter once per load, and propagates lookup errors.
Validate the decoded configuration before opening resources.

The [minimal](../../examples/standalone/aws/parameterstore/minimal) and
[composed](../../examples/standalone/aws/parameterstore/composed) examples
run with a fake store. The composed example loads a local file with Viper.
Run `make example-e2e` from the repository root for the AWS Emulator flow.
