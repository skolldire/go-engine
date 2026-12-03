# Contributing

Thank you for your interest in improving **go-engine**. This guide covers everything you need to contribute effectively.

---

## Table of Contents

- [Before you start](#before-you-start)
- [Environment setup](#environment-setup)
- [Workflow](#workflow)
- [Code conventions](#code-conventions)
- [Tests](#tests)
- [Commits](#commits)
- [Pull requests](#pull-requests)
- [Types of contribution](#types-of-contribution)
- [FAQ](#faq)

---

## Before you start

- Check [open issues](https://github.com/skolldire/go-engine/issues) to avoid duplicates.
- For large changes (new package, public interface change), **open an issue first** and describe the problem or proposal. This avoids discarded work.
- For bug fixes and small improvements, you can open a PR directly.

---

## Environment setup

**Requirements:**

| Tool | Version |
|---|---|
| Go | whatever `go.mod` declares — currently 1.27.4, and it is a hard floor |
| Make | any |
| golangci-lint | v2.14.0, pinned in `.github/workflows/lint.yml` |

The Go version is not a suggestion: every module sets it as the `go` directive,
so an older toolchain refuses to build. It is kept on a patched release
deliberately — see [COMPATIBILITY.md](../COMPATIBILITY.md#go-version-policy).

```bash
# Clone
git clone https://github.com/skolldire/go-engine.git
cd go-engine

# Everything a change must pass before it is pushed:
# lint, architecture, module versions, tests, and the example service.
make all
```

There is deliberately no setup step. `go.work` binds the modules together, so a
clone builds as it is.

### Sub-modules

The repository is ten Go modules. `make all` walks every one of them, so it is
what to run before pushing. To work on a single family:

```bash
cd aws && go test ./...
cd database/redis && go test ./...
```

### The gates, and what each is for

| Command | Catches |
|---|---|
| `make lint-arch` | the core importing an adapter, which is what the whole split exists to prevent |
| `make check-modules` | a module requiring a version a consumer cannot resolve — invisible locally, because `go.work` satisfies it |
| `make smoke` | the assembled consumer failing outside the workspace at the exact Go minimum |
| `make example` | a change that compiles but makes an application awkward to build |
| `make coverage-check` | critical packages dropping below 80% |

### End-to-end tests

The example service has a suite that runs against real backing services in
containers, managed by testcontainers:

```bash
make example-e2e     # needs a running Docker daemon
```

Without Docker the suite skips rather than fails, so `go test ./...` stays green
on a machine without it.

---

## Workflow

```
main/master
    └── feature/short-description    ← your branch
    └── fix/bug-description
    └── docs/what-it-documents
    └── refactor/what-it-refactors
```

1. Create a branch from `master`: `git checkout -b feature/health-kafka-checker`
2. Make atomic commits (see [Commits](#commits))
3. Run tests and linter before opening the PR
4. Open the PR against `master` using the [template](pull_request_template.md)

---

## Code conventions

### Package structure

Every package follows this strict convention:

```
pkg/my-package/
├── entity.go       # structs, interfaces, constants — no logic
├── service.go      # Service interface implementation
└── service_test.go # tests (mocks in mocks_test.go if extensive)
```

The public interface is always `Service`. The constructor is always `NewClient` or `NewService`.

### Style rules

- **No comments explaining what the code does** — names should be self-explanatory.
- Comment only the **why**: hidden constraints, non-obvious invariants, workarounds for external bugs.
- Do not add error handling for impossible scenarios. Trust framework and Go type guarantees.
- Do not introduce abstractions before having them in three places.
- `gofmt` and `golangci-lint` are requirements, not suggestions.

### Interfaces

- If you add a new client, define the interface in `entity.go` and verify the implementation satisfies it with `var _ Service = (*MyService)(nil)`.
- External clients (AWS SDK, Redis, etc.) are accessed through local interfaces (see `redisPinger`, `sqlPinger` in `pkg/health/checkers.go`) to enable testing without real infrastructure.

### Multi-module

- If your change requires a new external dependency, consider whether it belongs in the root module or a sub-module. AWS dependencies go in `aws/`, messaging in `messaging/`, databases in `database/*`.
- Do not add dependencies to the root module that are only needed in a sub-module.

---

## Tests

- Coverage has two tiers, and they are not the same number:
  - **CI enforces 80%**, and only on the packages listed as `CRITICAL_PKGS` in
    the `Makefile`: `pkg/engine`, `pkg/router`, `pkg/health`,
    `pkg/utilities/{resilience,error_handler,retry_backoff}`. That is
    `make coverage-check`, and it is the bar a pull request must clear to merge.
  - **Review expects 85%** on the code you add or change, anywhere in the
    repository. It is a review judgement rather than a gate, because a package
    of thin wrappers and one of branching logic do not deserve the same target.

  If you add a package that carries real logic, propose adding it to
  `CRITICAL_PKGS` in the same pull request.
- Use `testify/assert` and `testify/mock`.
- Mocks for external interfaces go in the same `_test.go` file where they are used, or in `mocks_test.go` if they are extensive.
- Do not mock the database or Redis if the test can use a real in-memory implementation. Mock the engine interfaces, not the full external clients.
- A test that passes with mocks but fails against the real implementation has no value.

```bash
# View coverage per function
go test ./pkg/health/... -coverprofile=cover.out && go tool cover -func=cover.out

# Clear cache (useful if tests use external files)
go clean -testcache && go test ./...
```

---

## Commits

We use [Conventional Commits](https://www.conventionalcommits.org/) with optional gitmoji:

```
<type>(<scope>): <short description in imperative form>

[optional body: what and why, not how]

[footer: BREAKING CHANGE: description | Closes #123]
```

**Allowed types:**

| Type | When to use |
|---|---|
| `feat` | New functionality |
| `fix` | Bug correction |
| `refactor` | Change that neither adds functionality nor fixes a bug |
| `test` | Tests only |
| `docs` | Documentation only |
| `chore` | Dependencies, CI, configuration |
| `perf` | Performance improvement |

**Examples:**

```
feat(health): add unified GET /health endpoint for ECS Fargate

fix(builder): prevent double health route mount when WithRouter called twice

docs(readme): add builder method reference table

BREAKING CHANGE: ServiceRegistry.Health type changed from health.Service to *health.HealthService <!-- removed-api-ok: historical commit message example -->
```

---

## Pull requests

- The PR must pass **all CI checks** (build, tests, lint) before review.
- One PR = one responsibility. Do not mix feat + refactor in the same PR if they are independent.
- Breaking changes must be documented in the PR body and in `CHANGELOG.md` under `[Unreleased]`.
- Update `CHANGELOG.md` in every PR that adds, changes, or removes observable behavior.
- If you change a public interface (`Service`, `Engine` methods, builder methods), update the README.

### Checklist before requesting review

```
[ ] go build ./... passes (all affected modules)
[ ] go test ./... passes; new and changed code is covered to ~85%
[ ] make coverage-check passes (80% on the critical packages)
[ ] golangci-lint run passes with no new warnings
[ ] CHANGELOG.md updated under [Unreleased]
[ ] README updated if the public API changed (builder, getters, YAML config)
[ ] No secrets or credentials in the diff
[ ] Reviewers identified
```

---

## Types of contribution

### New client or integration

1. Pick the family module it belongs to (`aws`, `messaging`, `http`,
   `database/<engine>`), or add a new one if its driver shares no dependency
   with an existing family.
2. Create `<module>/pkg/.../my-client/` with `entity.go` and `service.go`.
   Define a `Service` interface and a `NewClient`/`NewService` constructor
   taking `ctx` as its first argument.
3. Add `<module>/provider/my-client/` implementing `engine.Provider`: `Name`,
   `ConfigKey`, `Init(ctx, RawConfig, Deps)` and `Close(ctx)`. Return a pointer
   from `New` — the engine rejects value providers, because `Init` would
   otherwise run on a copy and its state would be discarded.
4. Expose a `From(e *engine.Engine, instance string)` helper so consumers do
   not type-assert by hand.
5. Add tests covering the new code to ~85%. Mocks go in the family's `testutil`.
6. Document it in that module's README using the provider API; `make lint-docs`
   fails if a README shows an API that no longer exists.

There is no central registry to edit and no getter to add to the engine. The
core imports no adapter, which is what `make lint-arch` enforces.

### New health checker

Implement the `health.Checker` interface:

```go
type Checker interface {
    Check(ctx context.Context) error
}
```

Add the constructor in `pkg/health/checkers.go` and tests in `health_test.go`.

### Bug fix

- Reproduce the bug with a test that **fails before** your fix.
- The test must **pass after** the fix.
- Document in the commit the exact scenario that was failing.

### Documentation

- Fix inaccurate code examples — compile them if possible.
- The README is the source of truth for the public API; keeping it accurate is as important as the code.

---

## FAQ

**Can I add a new dependency to the root module?**
Only if it is absolutely necessary and has no alternative in the stdlib. Discuss it in the issue before adding it.

**How do I test a client that requires real AWS?**
Use local interfaces (see `redisPinger`, `sqlPinger`) so tests can use mocks. Integration tests against AWS Emulator can be added as tests with `//go:build integration`.

**What if CI fails on the linter but the code works?**
The linter is a requirement. Fix the warnings before requesting review — we do not use `//nolint` except in justified cases with a comment explaining why.

**Where does SQL/GORM go?**
In its own module, `database/sql`. Register its provider and retrieve the client
by name:

```go
import (
    sqlprovider "github.com/skolldire/go-engine/database/sql/provider/sql"
    "gorm.io/driver/postgres"
)

// The dialector is supplied by the application, so the module never links
// every driver GORM supports.
eng, err := engine.New(ctx,
    engine.WithProvider(sqlprovider.New("main", postgres.Open(dsn))))
db, err := sqlprovider.From(eng, "main")
```

It is a separate module because GORM's dialects share no dependency with the
other stores, so a service using Redis never resolves them.
