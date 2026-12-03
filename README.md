# go-engine

Independent Go modules for building and composing services. Each adapter accepts
its own configuration and dependencies. Applications choose the tools they use
and own their shutdown order.

- [Engine and configuration](engine/README.md)
- [Standalone HTTP service](examples/standalone/app-http)
- [YAML-driven orders application](examples/assembled-app)
- [Module catalog](modules.tsv)
- [Migration guide](MIGRATION.md)
- [Release procedure](RELEASING.md)

This checkout requires Go 1.27.0 or later and uses a root `go.work`. Run `make all` for the
catalog, architecture, lint and test checks. Run `make example` to build and
test the assembled example.
