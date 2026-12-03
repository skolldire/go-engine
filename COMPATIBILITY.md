# Compatibility Policy

`go-engine` follows [Semantic Versioning](https://semver.org/).

## Modules

Modules have their own import paths and versions. See [RELEASING.md](RELEASING.md)
for release tracks and run `./scripts/modules.sh table` for the catalog.

## Before v1.0

Minor releases can change public APIs. Pin the module version your application
uses and consult its migration guide before upgrading. The
[root migration guide](MIGRATION.md) covers the legacy module split.

## From `v1.0` onward

Once `v1.0` is tagged:

- **Patch** (`v1.0.x`): bug fixes and security fixes only; no API changes.
- **Minor** (`v1.x.0`): additive, backward-compatible changes (new functions,
  new optional config fields, new adapters). Existing code keeps compiling.
- **Major** (`vX.0.0`): breaking changes, released on a new module path
  (`/v2`, `/v3`, …) per Go module rules.

### Deprecation window

A symbol scheduled for removal is marked with a `// Deprecated:` doc comment for
at least one minor release before it is removed in the next major. Deprecated
symbols keep working during that window.

## Public API

The compatibility policy covers exported APIs in released packages and
documented configuration keys. Test helpers, internal implementation, log
messages, and error text can change. Match errors with `errors.Is` or
`errors.As`.

Security fixes may change behavior in a patch release. See the affected
module's migration guide and [SECURITY.md](SECURITY.md).

## Go version policy

The minimum compiler version is **Go 1.27.0**. `make smoke` tests an external
copy of the assembled application with `GOWORK=off` and the exact compiler
version in its `go.mod`. Local replacements resolve against the checkout.

CI and `govulncheck` use the latest Go 1.27 patch. Deploy with the latest
security patch of a supported Go series. A raised minimum is a breaking
change and is recorded in the migration guide.

## OpenTelemetry global providers

`telemetry/otel.New` creates providers for explicit injection. The application
owns process-wide registration. See the
[OpenTelemetry module's global registration example](telemetry/otel/README.md).
