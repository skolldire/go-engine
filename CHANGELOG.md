# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Versioning follows [Semantic Versioning](https://semver.org/).

---

## [Unreleased]

### Experimental (not released)

- D59 / L11: explicit SQL pools and transactions, PostgreSQL/MySQL/MariaDB/SQLite adapters, injected pgx configuration, SQL configuration conversion and independent real-engine qualification.

- D57 (L10/L10b/L10c): named configuration instances and Snapshot.Keys, structural confmigrate, identifier migration guides and evidence checker, public API documentation with scoped lint, and bounded JWT fuzz minimization.

- L8 D58 version2 candidate: explicit httpapi assembly, separate operational server, single-use Run/RunListeners and memory HTTP example without engine. Router adds ServerConfig.Validate and drains admitted connections on Accept failure; not published.

- L5 D54/D55 candidates, closing wave 2: `validation` for structs with injected rules, no global validator and errors without values; `config/yaml`, a strict YAML source for `config` with bounded alias expansion and exact numbers, independent of Viper; not released.

- L4 D53 candidates: stdlib `httpclient` for a single origin with bounded transport, response size limit, whole-request timeout and explicit redirects, plus the optional `httpclient/resty` adapter with resty retry off; resilience and observability composed from outside, independent consumers; not released.

- L3 D52 candidate: provider-neutral asymmetric auth/jwt verifier, explicit claims, bounded coalesced JWKS refresh and safe HTTP middleware with JSON claim copies (D52.3), independent consumers and validated error boundaries; not released.

- L2 D51/D51.1/D51.2 candidates: stdlib neutral router with explicit host/proxy/CORS policy and server, optional chi adapter, and separate health/pprof/metrics operations handler; not released.

- Independent router/errors candidate (D49): caller classification, safe Problem Details JSON, explicit request IDs and observable write failures; not released.

- Independent health candidate (D47): frozen bounded registry, persistent execution slots, private diagnostic causes and local PanicError/Goexit recovery; endpoints and drivers remain outside the module.
- Independent utilities candidate (D48): pure profile/text/collections/pointers, explicit scope input, rune-safe truncation and stdlib migration map; not released.
- Independent client/otel candidate (D46): API-only logical spans, one duration histogram, explicit failure policy and SDK harness; generic composed-only external dependency declarations.
- Independent telemetry/otel candidate (D45): native API providers, explicit sampling/limits, transferred lifecycle and revised native environment Resource merge; not released.
- D43 approved corrections: consumer-side resilience interfaces and ErrRejected, additive circuitbreaker.Run, isolated integration/config comparison harnesses, restored master docs and a single logging clock.
- D44 approved policy: slog is the library standard; logging/logrus leaves the plan and unreleased/independent Logrus declarations/graphs are rejected.

- Independent client/logging candidate (D42): generic completion middleware, backend-neutral Logger, optional duration and independent consumers; not released.

- Independent logging candidate: stdlib slog, explicit writer, structural redaction and D41 limits, offline consumers and reproducible verification; not released.

- Add D40 module catalog, generic verification and catalog-derived CI/release planning. Unapproved tools remain unreleased; coordinated version stays v0.30.0.

- Add independent resilience candidate, approved D39 and closed D32; see resilience/RELEASE_NOTES.md.

- Add independent ratelimit candidate with approved D38; see ratelimit/RELEASE_NOTES.md.

- Add independent circuitbreaker candidate with approved D37; see circuitbreaker/RELEASE_NOTES.md.

- Add independent retry candidate with approved D36 semantics; see retry/RELEASE_NOTES.md.
- Experimental standalone client candidate: generic I/O middleware composition, D35 validation, stdlib-only consumers and evidence; legacy BaseClient unchanged, no release.

- D34 revised config candidate: strict mapstructure/v2 v2.5.0, env.Resolver, independent config/viper with Viper v1.21.0, accepted native limitations and comparative engine validation; not released.

- Independent config candidate: JSON/env sources, bounded immutable snapshots, atomic strict decoding, injected reference resolution, standalone consumers and autocontained validation (D34); not released.

- Complete the standalone concurrency candidate: fixed workers, atomic count/weight/key admission, Job/Future tracking, keyed FIFO with round-robin, explicit key failure policies, drain/cancel shutdown, weighted batches and FIFO weighted limiter. No external dependencies, including tests.
- Break the unpublished streaming prototype signatures: StreamConfig/StreamResult, From returning an error, BatchConfig plus weight, and LimiterConfig/Acquire(ctx, weight).
- Add unit/race/fuzz/lifecycle/composition tests and offline minimal/composed consumers. Freeze/deprecate task_executor without changing its runtime behavior; document removal in the migration release.
- Proposed version: concurrency/v1.0.0. Stable acceptance remains pending E6 (manifest and authorization) and E7 (consumer against a real tag); no tag is created by this change.

### Removed
- Removed duplicate files with ` 2` and ` 3` suffixes introduced during integration; duplicate Go declarations prevented compilation.
- **`pkg/app` and `pkg/config/viper` (BREAKING)**: deleted outright, with no deprecation window. `app.NewAppBuilder()` and the 39 `Engine` getters are replaced by `engine.New(ctx, opts...)` and `engine.Get[T]` / the per-provider `From` helpers. `pkg/app/build` went with them (it was dead API).
- **`pkg/utilities/telemetry` (BREAKING)**: the deprecated facade is merged into `pkg/telemetry/otel`. `Metrics`, `Tracer`, `Telemetry`, `NewTelemetry`, `NewOperation` moved verbatim; the constructor now takes `otel.OTELConfig` (keys `exporter_endpoint`/`sampling_rate`) instead of the old `telemetry.Config`. New `otel.NewTelemetryFrom(provider, cfg)` wraps a provider owned by someone else.
- **`rest.Config.WithResilience` / `rest.Config.Resilience` (BREAKING)**: the deprecated flag and its `resolveResilience` shim are gone. Use the `Retry` and `CircuitBreaker` blocks; a nil block means that decorator is not installed. Other clients keep `WithResilience` — it belongs to `client.BaseConfig` and is unchanged.

### Changed
- Resolved integration conflict markers across module manifests, checksums, workflows and documentation; refreshed dependencies across all workspace modules. `make test`, `make lint` and `make tidy` now also cover the example module, and tidy stops on the first failure.
- **Multi-module repository (BREAKING — module layout)**: go-engine is split into nine modules, one per adapter family: the core at the root plus `aws`, `messaging`, `http`, `database/{sql,redis,mongodb,memcached}` and `preset/full`. A consumer downloads only what it imports — a pure HTTP service goes from 115 `require` lines to 55. `go.work` and relative `replace` directives cover local development; the release pipeline now pushes a directory-prefixed tag per sub-module.
- **Import paths moved (BREAKING)**: `pkg/app/router` → `pkg/router` (it was core, not legacy); `pkg/clients/rest` → `http/pkg/rest`; `provider/*` → `<family>/provider/*`; `preset/aws` → `aws/preset`. `provider/otel` and `preset/http` stay in the core module.
- **`pkg/testutil` split (BREAKING)**: it keeps `MockLogger` and the context helpers. The adapter mocks move to the module of the adapter they imitate — `aws/pkg/testutil` (S3, SQS), `http/pkg/testutil` (REST), `database/redis/pkg/testutil` (Redis). Keeping them in the core forced every consumer to resolve the AWS SDK just to get a logger double.
- **`make lint-arch` is now structural**: it reads the core module's `go.mod` for adapter SDKs and family modules, rather than grepping for import strings. `make test`, `make lint`, `make lint-deps` and the new `make tidy` walk every module.
- **Go 1.27.4 floor (BREAKING)**: every module and `go.work` now declare `go 1.27.4`. golangci-lint is pinned to v2.14.0, the first release built with Go 1.27 — older binaries refuse a module that targets a newer Go.
- **Dependencies refreshed**: every module upgraded to its latest compatible versions (AWS SDK v2, OpenTelemetry v1.47.0, gRPC v1.84.0, `golang.org/x/*`, go-redis v9.23.0, amqp091-go v1.15.0, GORM v1.31.2, testify v1.12.1, among others).

### Security
- **GO-2026-6505** (OpenTelemetry OTLP exporters could leak endpoint URLs in info logs): fixed by `go.opentelemetry.io/otel/exporters/otlp/otlptrace{,/otlptracegrpc}` v1.47.0.
- **GO-2026-6348** (heap exhaustion via HTTP/2 DATA frame fragmentation in gRPC): fixed by `google.golang.org/grpc` v1.84.0.

### Added
- Independent `concurrency` module with no dependencies: bounded worker pools, composable channel pipelines, fan-out/fan-in, timed batches and a shared context-aware limiter. CI verifies an external consumer with the workspace and network disabled. Task cancellation is cooperative and never detaches running work.
- **`database/sqlc` module**: a `database/sql` client for [sqlc](https://sqlc.dev)-generated code, for the projects where GORM is more machinery than the problem needs. `sqlcdb.Client` satisfies the `DBTX` interface sqlc emits, so the generated `New(db)` takes it directly and every query gets the framework's timeout, logging and health check. It resolves no external dependency beyond the core — it is its own module precisely so that choosing it does not link GORM anyway. `sqlcdb.InTx(ctx, client, queries.WithTx, fn)` runs generated queries in a transaction with rollback on error and on panic; `Tx`/`TxWithOptions` take the raw `*sql.Tx`.
- **`sqlc` provider** (`database/sqlc/provider/sqlc`): reads `sqlc_clients`, registers as `sqlc:<instance>` and contributes a health check. Unlike the GORM provider nothing is injected in Go — the driver is a name in the YAML backed by a blank import (`_ "github.com/jackc/pgx/v5/stdlib"`), with `WithConnector` for credentials a DSN cannot carry. The two SQL providers use different sections and different component names, so an application chooses one when it assembles the engine, or registers both.
- **Cognito group management** (`aws/pkg/clients/cognito`): `Service.AddUserToGroup(ctx, username, group)`, `RemoveUserFromGroup(ctx, username, group)` and `ListGroupsForUser(ctx, username)`. They map `AdminAddUserToGroup` / `AdminRemoveUserFromGroup` / `AdminListGroupsForUser` (paginated) and read `UserPoolID` from the client `Config`. Consumers no longer need a direct dependency on the AWS SDK to assign roles.
- **S3 presigned uploads** (`aws/pkg/clients/s3`): `Service.GetPresignedPutURL(ctx, key, contentType, expiration)` — symmetric to `GetPresignedURL`; generates a presigned `PUT` URL for direct client→S3 uploads. `expiration=0` defaults to 15 minutes.
- **JWT middleware** (`pkg/app/router`): `JWTMiddleware(cfg)` validates RS256 Bearer tokens offline via JWKS with a TTL-based cache (default 1 h). Falls back to stale keys on JWKS fetch failure.
- `AppBuilder.WithJWTAuth(cfg router.JWTAuthConfig)` — registers the middleware after `WithRouter`.
- `router.Claims` struct with `Sub`, `Email`, `Username`, `Groups`, `TokenUse`, `Raw`.
- `router.ClaimsFromContext(ctx)` — retrieves validated claims from the request context.
- `router.RequireGroup(groups...)` — chi middleware that enforces Cognito group membership (403 on failure).
- 25 tests for JWT middleware covering: valid token, expired, wrong key, issuer/audience mismatch, slice audience, `client_id` audience (Cognito access tokens), skip paths, `RequireGroup`, stale cache fallback, JWKS server unreachable. Coverage: 81.4%.
- `make lint-arch` Makefile target: scans `pkg/` for `gorm.io/gorm` imports and exits 1 on violation. Enforces the architectural boundary that GORM stays inside the `database/sql` sub-module.
- `make lint` Makefile target: runs `golangci-lint run ./...`.
- README section `## JWT authentication` with builder wiring, claims extraction, and `RequireGroup` examples.
- README section `## SQL and hexagonal architecture`: anti-pattern vs correct pattern with full code examples.
- 6 sub-module READMEs: `aws/`, `messaging/`, `database/sql/`, `database/redis/`, `database/mongodb/`, `database/memcached/`.
- Main README rewritten: 366 lines covering all builder methods, Engine getters, health, resilience, error_handler, app_profile, OTEL, observability, JWT, and messaging decision table.
- `GET /health` unified endpoint returning `{status:"healthy"/"unhealthy", checks[], latency_ms}` — designed for ECS Fargate health checks.
- `AppBuilder.RegisterHealthChecker(name, checker)` — registers checkers fluently; auto-mounts `GET /health` on the router when both the health service and router are available.
- `health.HealthResponse` and `health.CheckResult` public types for the new endpoint.
- Constants `HealthStatusHealthy`, `HealthStatusUnhealthy`, `CheckStatusOK`, `CheckStatusError` in `pkg/health`.
- `CHANGELOG.md` (this file).
- `.github/CONTRIBUTING.md` contribution guide.

### Changed
- **Cognito `Service` interface extended (BREAKING — minor)**: `cognito.Service` now embeds the new `cognito.GroupService` interface (`AddUserToGroup`, `RemoveUserFromGroup`, `ListGroupsForUser`). External types that implement `cognito.Service` directly must add these three methods (or embed `cognito.GroupService`). Acceptable in this pre-1.0 release; the built-in `*cognito.Client` already implements them.
- **Single Go module (BREAKING — module layout)**: go-engine is now a single module. The nested `go.mod`/`go.sum` of `aws/`, `messaging/`, `database/memcached/`, `database/mongodb/`, `database/redis/` and `database/sql/` were removed; their packages now belong to the root module. **Import paths are unchanged** (`github.com/skolldire/go-engine/aws/...`, `.../database/sql/...`, etc.). Consumers can now run `go get github.com/skolldire/go-engine@vX && go mod tidy` with **no `replace` directives**. Removed the local `replace` block from the root `go.mod` and the `go.work`/`go.work.sum` workspace files.
- **JWT auth error shape (BREAKING — minor)**: `JWTAuth` and `RequireGroup` (`pkg/app/router`) now respond with an `error_handler.CommonApiError` body (`{"code","msg","details":{"reason":...}}`) instead of the flat `{"error":"<code>"}`. 401 responses use `code: "ER-401"`; 403 (RequireGroup) uses `code: "ER-403"`. `details.reason` holds a stable value: `missing_token`, `invalid_token`, `expired_token` or `forbidden`. This unifies the error taxonomy with the rest of the API (same shape as `error_handler.HandleApiErrorResponse`). Note: the expired-token reason changed from `token_expired` to `expired_token`.
- `ServiceRegistry.Health` type changed from `health.Service` to `*health.HealthService` to allow direct `Register` calls from the builder without type assertions.
- `AppBuilder.WithHealth` now calls `mountHealthIfReady()` internally; health routes mount regardless of whether `WithRouter` is called before or after.
- README rewritten as a persistent API reference: builder method table, Engine getter tables, module map, and package conventions.
- `.github/pull_request_template.md` simplified and translated to English.

---

## [v0.14.0] — 2026-05-28

### Changed
- **Multi-module refactor**: all AWS clients (Cognito, SQS, SNS, SES, S3, SSM, DynamoDB, AWS facade, inbound adapters) moved to the `aws/` sub-module (`github.com/skolldire/go-engine/aws`).
- Messaging clients (Kafka, RabbitMQ, gRPC client/server) moved to the `messaging/` sub-module (`github.com/skolldire/go-engine/messaging`).
- Database clients (Redis, MongoDB, Memcached) moved to dedicated sub-modules under `database/`.
- CI updated to build and test each sub-module independently.
- Root `go.mod` updated with `replace` directives for local sub-module resolution.

> Note: `v0.13.0` and `v0.14.0` point to the same commit — both tags mark this refactor.

---

## [v0.12.0] — 2026-05-27

### Added
- Kafka client with `Producer` and `Consumer` interfaces (`pkg/integration/kafka`).
- `AppBuilder` wires Kafka client from the `kafka:` section of the config YAML.
- `Engine.GetKafkaProducer()` and `Engine.GetKafkaConsumer()` getters.
- Kafka checker for health monitoring (`kafka.Checker`).

---

## [v0.11.0] — 2026-05-27

### Added
- `pkg/utilities/logger/logrusadapter`: Logrus adapter implementing the `logger.Service` interface with ECS log format.
- `pkg/app/default_logger.go`: internal default logger used during builder initialization before user config is loaded.
- `pkg/utilities/logger/writer.go` and ECS field mapping.

### Changed
- Viper service improved: better error messages, cleaner config loading path.
- Logger `SetLogLevel` now returns an error instead of panicking on invalid level.

---

## [v0.10.0] — 2026-05-26

### Added
- `pkg/telemetry/otel`: OpenTelemetry provider with OTLP/gRPC exporter for metrics and traces.
- `AppBuilder.WithOTEL(cfg)` — initializes the OTEL provider and registers its `Shutdown` in the router's graceful shutdown sequence.
- `Engine.GetOTELProvider()` getter.
- `pkg/health`: complete health check package — `HealthService` (concurrent checker execution), `HTTPHandler` (`/live`, `/ready`, `/deps`), and checkers `SQLChecker`, `RedisChecker`, `HTTPChecker`.
- `AppBuilder.WithHealth(cfg)` — creates and registers the `HealthService`.
- `Engine.GetHealthService()` getter.
- `CLAUDE.md` added to document codebase conventions for AI-assisted development.

---

## [v0.9.0] — 2026-01-21

### Changed
- Dependency updates across all modules.

---

## [v0.8.0] — 2026-01-15

### Added
- Full MFA implementation: TOTP and SMS challenges, session management, software token association and verification.
- Cognito service split into dedicated files: `authentication.go`, `mfa.go`, `password.go`, `session.go`, `token.go`.
- `password.go`: change password, forgot password, confirm forgot password flows.
- `session.go`: session management helpers.
- `token.go`: token refresh and revocation.

---

## [v0.7.0] — 2026-01-09

### Added
- Cognito MFA methods: `AssociateSoftwareToken`, `VerifySoftwareToken`, `SetUserMFAPreference`, `GetUserMFAStatus`, `RespondToMFAChallenge`.
- MFA test coverage (`mfa_test.go`, `session_test.go`).

---

## [v0.6.0] — 2026-01-06

### Changed
- Dependency upgrades.

---

## [v0.5.0] — 2026-01-06

### Added
- `pkg/clients/cognito`: full Cognito authentication client — user registration, confirmation, authentication, JWT validation, token refresh, sign-out.
- `Engine.GetCognito()` getter.
- JWKS validation with public key caching (`jwks.go`).

---

## [v0.4.0] — 2026-01-05

### Fixed
- Additional linter violations and test corrections following the v0.1.0 refactor.

> Note: `v0.3.0` and `v0.4.0` point to the same commit.

---

## [v0.3.0] — 2026-01-05

### Fixed
- Linter violations and test corrections across the codebase.

---

## [v0.2.0] — 2026-01-05

### Fixed
- CI workflow configuration errors introduced in v0.1.0.

---

## [v0.1.0] — 2026-01-05

### Added
- `AppBuilder` fluent builder pattern replacing the previous ad-hoc initialization.
- `ServiceRegistry`: centralized registry for multi-instance clients (maps keyed by name).
- `ConfigRegistry`: configuration maps per Clean Architecture layer (repositories, use cases, handlers, batches).
- Multi-instance support for SQS, SNS, DynamoDB, Redis via `*_clients` YAML arrays.
- `pkg/clients/rabbitmq`: RabbitMQ client via amqp091-go.
- `pkg/clients/grpc`: gRPC client.
- `pkg/server/grpc`: gRPC server.
- `pkg/clients/ssm`: AWS SSM Parameter Store client.
- `Engine.GetCustomClient(name)` / `AppBuilder.WithCustomClient(name, client)` for arbitrary client injection.
- Full test suite for `pkg/app` (builder, registry, initializer, router).
- `pkg/app/build` package for request/response construction helpers.
- CI: `version.yml` workflow for automatic tagging.

### Changed
- `pkg/clients/rest` split into `simple` and `advanced` sub-packages.
- S3 and SES client tests significantly expanded.

### Removed
- SQL/GORM auto-initialization removed from the engine. Use `WithCustomClient` to inject GORM connections.

---

## [v0.0.15] — 2025-09-12

### Added
- `pkg/clients/s3`: AWS S3 client (upload, download, delete, presigned URLs).
- `pkg/clients/ses`: AWS SES client (send email, send templated email).
- REST client split into `advanced` (full options) and `simple` (minimal config) variants.

---

## [v0.0.14] — 2025-08-22

### Added
- `pkg/utilities/telemetry`: OpenTelemetry metrics integration (counters, histograms, gauges).
- DynamoDB service mock (`pkg/database/dynamo/mock`).

---

## [v0.0.13] — 2025-04-07

### Fixed
- Redis `SAdd` TTL handling corrected.

---

## [v0.0.12] — 2025-04-04

### Changed
- Redis client configuration fields updated.

---

## [v0.0.10] — 2025-04-03

### Added
- `pkg/clients/grpc`: initial gRPC client with multi-service support.

---

## [v0.0.9] — 2025-04-01

### Added
- Redis `SAdd` operation with TTL support.

---

## [v0.0.8] — 2025-03-31

### Added
- `pkg/utilities/circuit_breaker`: gobreaker wrapper.
- `pkg/utilities/retry_backoff`: exponential backoff retry.
- `pkg/utilities/task_executor`: bounded concurrency worker pool.
- `pkg/utilities/resilience`: combined resilience primitives.

---

## [v0.0.7] — 2025-03-31

### Changed
- Router configuration fields updated (timeouts, CORS, trusted proxies).

---

## [v0.0.1] — 2025-03-27

### Added
- Initial framework: `AppBuilder`, chi-based HTTP router, Viper config, Logrus logger.
- AWS clients: SQS, SNS, DynamoDB (single instance).
- Redis client (single instance).
- `pkg/utilities/logger`: Logrus wrapper with ECS format.
- `pkg/utilities/validation`: go-playground/validator global instance.
- `pkg/utilities/error_handler`: centralized error types.

---

[Unreleased]: https://github.com/skolldire/go-engine/compare/v0.14.0...HEAD
[v0.14.0]: https://github.com/skolldire/go-engine/compare/v0.12.0...v0.14.0
[v0.12.0]: https://github.com/skolldire/go-engine/compare/v0.11.0...v0.12.0
[v0.11.0]: https://github.com/skolldire/go-engine/compare/v0.10.0...v0.11.0
[v0.10.0]: https://github.com/skolldire/go-engine/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/skolldire/go-engine/compare/v0.8.0...v0.9.0
[v0.8.0]: https://github.com/skolldire/go-engine/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/skolldire/go-engine/compare/v0.6.0...v0.7.0
[v0.6.0]: https://github.com/skolldire/go-engine/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/skolldire/go-engine/compare/v0.4.0...v0.5.0
[v0.4.0]: https://github.com/skolldire/go-engine/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/skolldire/go-engine/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/skolldire/go-engine/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/skolldire/go-engine/compare/v0.0.15...v0.1.0
[v0.0.15]: https://github.com/skolldire/go-engine/compare/v0.0.14...v0.0.15
[v0.0.14]: https://github.com/skolldire/go-engine/compare/v0.0.13...v0.0.14
[v0.0.13]: https://github.com/skolldire/go-engine/compare/v0.0.12...v0.0.13
[v0.0.12]: https://github.com/skolldire/go-engine/compare/v0.0.10...v0.0.12
[v0.0.10]: https://github.com/skolldire/go-engine/compare/v0.0.9...v0.0.10
[v0.0.9]: https://github.com/skolldire/go-engine/compare/v0.0.8...v0.0.9
[v0.0.8]: https://github.com/skolldire/go-engine/compare/v0.0.7...v0.0.8
[v0.0.7]: https://github.com/skolldire/go-engine/compare/v0.0.1...v0.0.7
[v0.0.1]: https://github.com/skolldire/go-engine/releases/tag/v0.0.1
