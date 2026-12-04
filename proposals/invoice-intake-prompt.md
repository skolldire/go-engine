# Prompt — invoice-intake

Act as a Staff Backend Engineer specializing in Go, hexagonal architecture
and AWS. Build **invoice-intake**, a public reference application that accepts
invoices and receipts, verifies their uploads, extracts financial data and
classifies expenses. Optimize for a small, understandable production design.
Write code, tests, and documentation in English.

## 1. Deliverable and workflow

Before writing code, deliver a short design for approval. Include the directory
tree, Go signatures for the application ports, DynamoDB keys and access
patterns, state transitions, and a sequence diagram for redelivery. Name the
published go-engine APIs each adapter will use. Wait for approval of that
design, then deliver in verifiable slices: domain, use cases, infrastructure
adapters, API and workers, local E2E, then CI and documentation.

Use these entry points:

- `cmd/api` for HTTP intake and reads.
- `cmd/relay` for discovering pending work and dispatching the outbox.
- `cmd/worker` for SQS polling.
- `cmd/worker-lambda` for Lambda's SQS event source mapping.

Put business types in `internal/domain`, use cases and their interfaces in
`internal/application`, and implementations in `internal/adapter`. Keep
domain and application independent of go-engine and AWS SDK types. Use
manual constructor injection, explicit YAML configuration, slog and
`signal.NotifyContext` for long-running commands. Use `engine.Stack` where
several resources need ordered shutdown.

## 2. Pin published go-engine modules

Use the following versions under `github.com/skolldire/go-engine/`, adding
only the modules the application imports. Verify the signatures in the tagged
READMEs and source or with `go doc` against the published packages. Build in
CI with `GOWORK=off`, with no local checkout or local replacements.

| Version | Modules |
| --- | --- |
| `v0.2.0` | `aws/storage`, `aws/bedrock`, `aws/textract`, `aws/table`, `aws/queue`, `llm`, `llm/bedrock`, `llm/openai` |
| `v0.1.0` | `aws/core`, `aws/durable`, `aws/lambdaevents`, `outbox`, `llm/otel`, `config`, `config/yaml`, `engine`, `router`, `router/chi`, `router/errors`, `router/operations`, `health`, `logging`, `telemetry/otel` |

Reuse the library for protocols, validation, and infrastructure patterns.
Write application code for decisions about tenants, invoice states, expense
categories, retry ownership, relay discovery, and reporting. Use the AWS SDK
only at the infrastructure edge when an essential API is missing, and
document why. Keep fixture and live implementations at the same port.

## 3. Product and HTTP contract

- `POST /v1/receipts` accepts `Idempotency-Key`, expected size, declared MIME
  type, and SHA-256. Reserve a tenant-scoped receipt in `pending_upload` and
  issue a short-lived direct S3 upload with `PresignUpload`. Return the URL
  and required headers. Check a fingerprint of the original request on
  replay. Return 409 for the same key with a different request. Document how
  clients renew an expired URL for the existing receipt.
- `POST /v1/receipts/{id}/confirm` verifies the stored object with
  `ConfirmUpload`. Enable S3 versioning, persist the confirmed VersionID and
  commit `queued` with a stable `receipt.queued` event. Repeated confirmation
  must preserve the original version and event identity. Require a version
  ID for live Textract processing.
- `GET /v1/receipts/{id}`, `GET /v1/receipts?from=&to=&category=&cursor=` and
  `GET /v1/reports/monthly?month=YYYY-MM`. Use `QueryPage` and appropriate
  indexes or projections. Define date semantics, tenant and filter scoping
  for cursors, ordering, currency grouping and any projection lag.
- Use a validated `X-Tenant-ID` for this reference app. Document the production
  trust boundary where tenant identity comes from a verified JWT. Scope
  storage keys, database reads, queue work and deduplication to the tenant.
  Add problem+json errors, request IDs, timeouts, body limits and health
  endpoints with real dependency probes. Keep login and frontend out of scope.

## 4. DynamoDB persistence, outbox and inbox

Use `aws/table.Client[durable.Record]` with a DynamoDB table that has string
`PK` and `SK`. Use `aws/durable` for the atomic transitions below. Keep the
aggregate key tenant-scoped and within the adapter's length limits. Document
the physical rows, including the state, outbox and inbox prefixes owned by
the library. Model `pending_upload → queued → processing → processed | failed`
with optimistic versions. Keep request idempotency and discovery locators in
explicit application records. Use conditional writes or transactions.

- `Stage(ctx, aggregate, state, expected, event, token)` commits the confirmed
  state and its outbox record in the same transaction. Include a stable event
  ID and correlation headers. The confirmation endpoint does not publish
  directly to SQS.
- `DispatchPage(ctx, aggregate, cursor, limit, publisher)` calls an
  `outbox.Publisher` that forwards event ID and headers to SQS. Schedule
  discovery in the application because `DispatchPage` accepts one known
  aggregate at a time. Design an enumerable locator created no later than
  receipt reservation and a reconciliation pass that can recover work
  without a successful post-confirm wake-up. Specify how it pages and how
  old locators are retired safely. Treat the relay as at-least-once and
  expect duplicate publication if publishing succeeds before the outbox
  acknowledgement is recorded.
- `ApplyOnce(ctx, aggregate, consumer, eventID, body, state, expected)` commits
  the terminal state and inbox marker together. Use the logical outbox event
  ID carried in the body because repeated publishes can produce different SQS
  message IDs. Keep the fingerprint input stable across those deliveries.
  Acknowledge an already committed delivery. Treat reused IDs with a different
  payload as a conflict. Check terminal state before making external calls
  and use optimistic writes for checkpoints. Document which provider calls
  may repeat on a crash or a concurrent delivery. Inbox deduplication covers
  the database effect.
- Keep large artifacts outside DynamoDB items. Bound serialized state and
  event sizes. Distinguish authoritative state from read projections, and
  test delayed projections, concurrent writes and cross-tenant access.

## 5. Async Textract and classification

Start the job with `StartExpenseAnalysis(ctx, textract.ExpenseSource{
Key: key, VersionID: version, ClientToken: token})`. Derive the same token
from tenant, receipt ID, and object version for every attempt of the same
job. Persist the JobID as an optimistic checkpoint. A retry after job start
but before checkpoint persistence must use the same token and object version.

Use bounded `GetExpenseAnalysis(ctx, jobID, cursor, limit)` calls, following
`ExpensePage.Next` until empty. `WaitExpenseAnalysis` can wait within a small
budget and returns the first available page. Handle `IN_PROGRESS` with a
retryable delivery result and a documented visibility and redrive budget.
Handle `FAILED` and `PARTIAL_SUCCESS` explicitly, with a safe stored reason
and tests. Cover job expiry, cancellation, paginated results, and restart
from the persisted JobID. The published adapter exposes start and polling.
Scope SNS completion notifications out of this implementation.

Normalize vendor, tax identifier, date, subtotal, taxes, total, currency and
line items from available data. Preserve confidence and source fields when
useful. Represent missing values explicitly. Domain money is integer minor
units with an ISO 4217 currency. Use exact decimal conversion and let the
domain decide arithmetic and date anomalies.

Use `llm.ConverseJSONWithUsage` with `llm/bedrock` in AWS and
`llm/openai` for an OpenAI-compatible local model such as Ollama. Enable
backend and model selection through YAML. Version the prompt and store its
version with the result. Include only the fields the classifier needs.
Treat extracted text as untrusted data and test prompt injection. Require a
validated category from `food, transport, lodging, office, software, other`,
a normalized merchant and suggested anomalies. Use temperature zero where
supported, bounded tokens and timeouts, and record reported usage. Allow one
validation retry. Respect throttling and retry timing separately. Store safe
errors and keep document content, tax IDs and prompts out of logs and spans.

## 6. One SQS handler, two deployment modes

Define the typed transport adapter once in `internal/adapter/inbound/queue`,
with signature `func(context.Context, queue.Message[ReceiptQueued]) error`.
Map the transport DTO to a domain-facing use-case input in that adapter.
Use the same handler in both commands:

```go
// cmd/worker
err := queue.ConsumeJSON(ctx, client, handle, consumeOptions)

// cmd/worker-lambda
lambda.Start(lambdaevents.SQS(handle, sqsOptions))
```

Configure `MessageTimeout`, `TransportAttempts`, visibility, backoff and
concurrency for polling. Configure the Lambda event source mapping with
`ReportBatchItemFailures`, an appropriate deadline margin, visibility and
redrive policy. Keep retryable failures distinguishable from permanent
ones. Configure the source DLQ and document when terminal failures should
be stored and acknowledged versus redriven. Propagate tracing across SQS
using injected hooks and test that the outbox relay preserves the headers.
Use standard SQS and demonstrate redelivery in both modes. Keep polling and
Lambda runtime setup in their composition roots.

## 7. Tests, local environment, and readiness

- Table tests and fuzzing for transitions and money. Fake-port tests for
  application behavior, including upload conflicts, retries, pagination,
  classification validation, and tenant isolation. Aim for at least 80%
  coverage in domain and application and run `go test -race ./...`.
- Test the outbox with a crash after staging and a lost acknowledgement
  after publication. Test Textract restart after a lost JobID write. Process
  the same logical event with two different SQS IDs and assert a single
  terminal update. Test an independent failure in a Lambda batch and assert
  only the failed record ID is returned. Use `lambdatest` for contract tests.
- Provide Docker Compose with official AWS Emulator, a bootstrap script for
  a versioned S3 bucket, SQS/DLQ and DynamoDB, and optional Ollama.
  Verify the installed emulator's Textract, Bedrock and Lambda runtime
  support. When real inference is unavailable, use a named extraction
  fixture and an explicitly selected model backend. Report emulator,
  protocol fixtures, local model execution and real AWS tests separately.
  Make actual AWS execution opt-in. If the emulator rejects
  `provided.al2023`, verify the Go Lambda handler by event contract and
  keep runtime deployment verification explicit.
- Provide `make run-api`, `run-relay`, `run-worker`, `test`,
  `test-integration`, `e2e`, `lint` and `eval`. Include a small anonymized
  classification corpus and report accuracy with the selected real model.
  Run lint, race tests, emulator integration and govulncheck in GitHub Actions.
- Include a non-root multi-stage Dockerfile, least-privilege IAM per entry
  point, an English README with curl examples and Mermaid architecture, and
  ADRs for architecture, async extraction, DynamoDB/queue consistency,
  classification and runtime portability. Read secrets from the
  environment or the runtime credential chain. Finish with the commands
  run, coverage, evaluation results if available, and concrete limitations.
