# validation

The module defines the struct validation interface, configuration, custom
rules and structured errors. Applications inject a `validation.Validator`;
the composition root can construct one with `validation/playground.New`.

Pass request context to `Struct` and inspect failures with
`errors.As(err, &failures)`, where failures has type `validation.Errors`.
See the [adapter](playground/README.md) for struct tags and construction.
