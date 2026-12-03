# L11 / D59 execution record

2026-11-23, feature/split HEAD09b9b16. Prior staged L10 preserved; initial full status in RELEASING.md L11. Approved mysql v1.10.2, modernc/sqlite v1.63.0, pgx/v5 v5.11.0 with injected ConnConfig. Toolchain Go1.27.4 darwin/arm64. Implementation and qualification in progress; no acceptance/publication claimed yet.


## Qualification checkpoint — 2026-11-23

D59, driver versions and injected pgx ConnConfig approved; MySQL UTC-only precision
also approved. Initial feature/split HEAD09b9b16,141 prior L10 staged paths preserved;
new L11 changes remain unstaged/untracked. No index mutation, commit, push or tags.
No legacy production changed. Modules/workspace and eight independent consumers
registered through catalog conventions; no Makefile/workflow/per-module scripts.

Executed Go1.27.4 darwin/arm64, GOTOOLCHAIN=local, GOWORK=off,
GOCACHE=/private/tmp/go-engine-build-cache, offline guards with GOPROXY=off and
GOFLAGS=-mod=readonly. Existing golangci-lint2.14.0 built with Go1.27.4. Dependencies
were added only in new modules/consumers/harness; existing versions were not updated.
Real server containers are Linux ARM64; this is NOT a Linux execution of Go tests.

PASS at this checkpoint: race/count10 at default GOMAXPROCS and1, vet, generic quick
(race20/default/1/4+vet), deps/consumers offline,30s fuzz targets, b.Loop/benchmem,
scoped lint, validate/lint-lists. Atomic/SQLite have separate stress campaigns;
server adapter factories have no own workers/locks, so native pool concurrency is
qualified through atomic plus the real harness, not a misleading empty stress run.
make all and make test passed; late targeted regression results are recorded in
RELEASING.md. Final acceptance is gated by the outstanding native BusyTimeout
precision and its final tests; no pending check is silently counted as approved.

Real harness: PostgreSQL17.6, MySQL8.4.6, MariaDB11.8.3, loopback ephemeral ports,
race/count10 default/1 and separate repeated concurrent transactions.8 workers ×10
transactions per backend; stress repeats each group3 times. UTC session +00:00 is
verified for both MySQL flavors. PGHOST/PGSERVICE/PGPASSFILE sentinels are set after
the application's SDK parsing; real connections succeed through injected config.
SQLC1.30.0 generated fixture exercises database/sql DBTX, WithTx, rollback and
sql.ErrNoRows over real SQLite. No hand-written fake queries are claimed as sqlc.
The standard goroutineleak profile passes. Service tests skip without addresses:
those skips are not the integration evidence; the explicit env campaigns are.

Native errors and caller errors preserve causes; explicit cleanup causes are
joined. Driver-owned asynchronous rollback may report only ErrTxDone, and a
panic/Goexit has no normal return channel for cleanup errors. No delivery/durable
commit or forced interruption promise. Live server SQL campaigns use explicit
TLS disable on isolated loopback; TLS chain/hostname policies have unit tests,
not a claimed exhaustive real-server/mTLS/version matrix.

Parity check/guides pass:1130 rows (1071 identifiers+59 capabilities),10 MIGRADO,
259 MIGRADO CON RUPTURA,556 PLANIFICADO,305 DESCARTE APROBADO;269 evidence rows.
Only28 sqlcdb identifiers and2 SQL capabilities were reclassified. GORM/providers
remain pending. Their production and consumers are unchanged.

First-version gorelease ran outside live go.mod in copied production-source trees:
-base=none -version=v0.1.0. Atomic exits0; adapters exit1 because atomic@v0.0.0 is
unpublished/offline. This is a distribution gate for L21, not fabricated history.
E6 v0.1.0 under D56.5; tracks remain unreleased/-. E7 real-tag consumers deferred.
Local ignored logs are diagnostics; this summary and RELEASING keep reproducible
commands/results. No Linux Go/CI run or published stability is claimed.

Commands from root: `scripts/check-module.sh database/sqlite deps|consumers|quick|fuzz|bench`; atomic/sqlite additionally stress. From module: `GOWORK=off go test -race -count=10 ./...`, repeat with `GOMAXPROCS=1`, then `go vet ./...`.

`CGO_ENABLED=0 go test -count=10 ./...` passes separately from race. Real memory/file tests cover writer MaxOpen1, reader pool/deferred/ro, scalar roundtrip, rollback/panic/Goexit/cancellation and literal escaped/relative/absolute paths. Memory may disappear when its last native connection is discarded. Native BusyTimeout uses signed32-bit milliseconds; the precision request remains pending at this checkpoint.


## Inventory boundary

| Origin | Destination | Decision | Required/executed evidence |
|---|---|---|---|
| sqlcdb generic pool construction | atomic plus selected backend.Open | adapt, explicit ownership/defaults | stdlib driver cases and real engine startup |
| sqlcdb DBTX/Tx/InTx | native DBTX/Pool.Tx/queries.WithTx | retain native signatures, remove replay/logging | generated sqlc1.30.0 success/rollback/ErrNoRows |
| sqlcdb DSN and normalized zeros | explicit local Config | manual migration where ambiguous | converter golden and rejection cases |
| gormsql/providers | L12/L20 | excluded from this implementation | remain PLANIFICADO |

SQL operation errors preserve observable native causes. No claimed support beyond
versions actually run, no server TLS/mTLS matrix claim, no production migration.
The one pending public-range precision is BusyTimeout; complete L11 acceptance
must wait for that response and final corresponding checks.

## SQLite BusyTimeout qualification — 2026-11-30

SQLite validates the native range of 0 through 2,147,483,647 whole
milliseconds and retains the 5-second default. SQLite tests verify rejection
of fractional or out-of-range durations and query the applied native
`PRAGMA busy_timeout` at both boundaries and the default.

On macOS ARM64 with Go 1.27.4, all four L11 modules and the SQL harness
passed `GOWORK=off go test -race -count=10 ./...`. Dependency boundaries and
all eight standalone consumers also passed. SQLite passed its race/stress
run and a separate run with `CGO_ENABLED=0`. The harness passed its real
SQLite sqlc fixture and `goroutineleak` check. External server cases were
skipped in this rerun. The earlier server campaign is recorded above.

The BusyTimeout fuzz target ran for 30 seconds with two workers and reported
10,726 executions. The fixture also passed `go vet ./...`.
