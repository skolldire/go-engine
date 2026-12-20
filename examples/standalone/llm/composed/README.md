# Composing application policies around LLM ports

Run from this directory with the repository's local module replacements.

```sh
GOWORK=off go run .
GOWORK=off go test -race -count=5 ./...
```

The executable prints a deterministic classification. The tests exercise
independent examples of application policy without network calls.

| Test | What the example demonstrates |
| --- | --- |
| TestInputBoundary | Trusted, versioned templates configured with missingkey=error, separate user role and a bounded inline PDF signature check |
| TestGenerationAffinity | A snapshot per operation, stale or contradictory evidence rejected, concurrent publication and rollback |
| TestFallbackBoundary | Recheck authorization before each destination. Stop on visible output, an ambiguous failure, a requested delay or an exhausted call budget |
| TestSharedBudget | Concurrent local reservations, settlement once and unknown usage held conservatively |
| TestReconcileAction | Bind an approval to an authenticated actor, tool version and exact argument bytes. Query after an interrupted commit |
| TestPairedEvaluation | Compare two deterministic fixtures on held-out inputs with repeated runs and population standard deviation |

The composition root supplies the clients, clock, permission check and
evidence binding the configured model, region, profile and stream protocol.
The example assumes one reviewed text-stream contract and preconfigured
clients with no hidden retries. Evidence must include the required settings
for that contract. Use separate snapshots for different policies. Clients
borrow shared transports. Drain active work before closing the process-owned
transport. An operation already sent cannot be recalled by revoking access.

The call limit counts logical provider invocations. A separate local budget
uses conservative upper bounds supplied by the application. Account for
each physical attempt at the transport boundary if a provider retries.
An unreported charge must be reconciled against provider records before
releasing the hold. Distributed admission requires a shared atomic store.

The journal test double represents one intent. In production use a durable
unique key, atomically persist the approved intent before sending, and commit
the outcome with any resulting events. Use an existing transaction with
inbox and outbox where applicable. If the destination cannot confirm an
uncertain result, stop for manual review. Verify caller authorization and
approval provenance before entering dispatch. Never log the arguments.

The evaluation test measures the mechanics of scoring. Its synthetic corpus
cannot establish model quality. Replace fixtures with opt-in, approved
providers in an isolated evaluation environment. Record model revision,
prompt, schema, corpus version, rubric, repetitions and human disagreements.

The stream example uses llm/routing. Missing or ambiguous Retry-After stops
the operation. An explicit zero or past HTTP date permits another admission
before visible output. Keep the original deadline across all destinations.
