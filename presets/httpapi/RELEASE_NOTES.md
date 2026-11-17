# L8 httpapi — D58 approved version2

## P1 preflight, contract and inventory

2026-11-17, feature/split HEAD42dccd3f8051a238a57201efbca6e727c13ab0c7, initial git status --porcelain empty. D56 is committed, no overlapping L10 changes at entry. Go1.27.4 darwin/arm64 from /Users/seven/sdk/go1.27.4; src/fmt has sources and GOTOOLCHAIN=local go test fmt passed. No toolchain download/directive/dependency update. Initial router consumer bind failed in sandbox; it is repeated with explicit loopback access, not replaced by a fake.

D58/D58.1–D58.4 approved version2: Config contains router/server and separate operations/router/server policy, RequestIDConfig(enabled/header/accept_incoming), recovery flag and nonnegative request timeout. Dependencies contain routes/middleware, operations.Health, optional metrics, ID generator and mandatory recovery callback when enabled. New returns Application with immutable handlers/server-value getters. Run/RunListeners own only HTTP listeners/serving goroutines, execute once, join failures and drain peers. No engine/lifecycle/externally-owned resource close. ServerConfig.Validate is an additive router method reusing the existing validator. WriteTimeout0 is unlimited and passes cross-budget constraints. Public errors ErrInvalidConfig/ConfigError(Field,Reason), ErrInvalidCall, ErrAlreadyStarted. Full API/defaults in README; no remaining architect question inferred from internal choices.

| origin | destination | action | proof |
|---|---|---|---|
| preset/http.Options returns WithRouter/WithHealth engine options | httpapi.New | adapt, explicit borrowed health and host/listen policy | pure construction/handlers |
| preset/full registers every declared provider/family | caller-selected dependencies | exclude equivalence | dependency guard/no SDK |
| legacy router implicit logger/compress/recover/ID/timeout | approved preset ID/recovery/timeout flags only | adapt | exact middleware order |
| engine reads Viper/CONF_DIR/SCOPE/PORT, owns signals/hooks | main flags/signal context plus Run | separate | no constructor I/O, startup/drain tests |
| legacy operations share API router/port | separate policy/handler/listener | develop | host/pipeline isolation |
| example engine.Get Redis repository/TTL | memory order store owned by example | adapt only HTTP demonstration | CRUD/errors/concurrent memory tests |
| L2 router composed repeats ID/recovery/errors/health/server setup | preset plus explicit callback/resources | reduce assembly | real composed consumer |

No production legacy/example migration, no L10/10b/10c, no workflow/Makefile/script edits. D56.5 approves v0.1.0, publishing remains L21/E7. Linux/CI not run. The historical checkpoint below is superseded by the final acceptance record.

## Historical checkpoint — superseded

Handlers, Run/RunListeners, memory example, consumers and catalog registration are implemented. Router adds Validate using unchanged checks and now drains admitted connections even after Accept failure; a net.Pipe/synctest regression passed. Initial assembly race tests and lint/dependency guards passed. Full socket campaigns were NOT executed: automatic approval review failed due account usage limit, explicitly not a safety rejection. No attempt bypassed that review. Full profile, Run loopback stress, fuzz/bench, example lifecycle, router regression, root checks, parity promotion, gorelease and final hashes remain pending. No full functional acceptance claimed. Additional non-socket targeted checks are being recorded separately.

Internal ownership rules: invalid calls do not consume startup; valid failed binds do. Listener wrappers close each underlying instance once. Same pointer passed for both listeners is invalid. Factories run outside locks and all route/dependency validation precedes them; arbitrary factory effects cannot be rolled back. Atomic single-use state is the only shared lifecycle state. Borrowed noncooperative handlers remain outside any promise of forced termination.


## Final local acceptance — 2026-11-17

Resumed from user-committed HEAD 9ad4b71350b79eefa177d47ffd30892b586a9bb3 with clean porcelain status. Current changes finish L8 only; no L10 work, index operations, commits, pushes, tags or release dispatches. Platform actually executed: macOS darwin/arm64, Go1.27.4, GOTOOLCHAIN=local. No Linux result is claimed.

The existing golangci-lint was located at `/Users/seven/Library/Caches/go-build/30/3072391d4938670e7d04009d97983dd69c2a7feb74a71ce871c9213e15cfbab9-d/golangci-lint`: version2.14.0 built with Go1.27.4. No installation/download was needed. Builds used GOCACHE=/private/tmp/go-engine-build-cache, lint cache=/private/tmp/go-engine-lint-cache, GOPROXY=off. Add that binary directory and /Users/seven/sdk/go1.27.4/bin to PATH.

Executed successfully:

```sh
GOWORK=off go test -race -count=5 ./... # preset; followed by go vet ./...
make check-module M=presets/httpapi MODE=deps
make check-module M=presets/httpapi MODE=consumers
make check-module M=presets/httpapi MODE=quick
make check-module M=presets/httpapi MODE=stress
make check-module M=presets/httpapi MODE=fuzz
make check-module M=presets/httpapi MODE=bench
# app-http: GOWORK=off go test -race -count=5 ./...; go vet ./...
# router: GOWORK=off go test -race -count=10 ./... at default GOMAXPROCS and 1; go vet ./...
scripts/modules.sh validate
scripts/modules.sh lint-lists
make lint
make lint-arch
make lint-docs
make check-modules
make test
# scripts/check-module.sh <router|router/operations|router/errors|health|logging> consumers
# harness/legacy-inventory: GOWORK=off go run . check
```

Generic quick additionally passed race/count20 at default GOMAXPROCS,1,4 and vet; final-quick.log includes the final error-joining tests. Final stress uses count3, ten rounds each of healthy loopback requests and actual TCP loopback listeners with alternating API/operations Accept failures. Gates are released and listener closure is asserted. Standard goroutineleak reports no leaks. A private bind-function seam makes second-bind rollback deterministic without reserving then releasing a port. Joined server/close causes remain discoverable. Invalid/repeated calls close transferred listeners. No promise of forcefully stopping borrowed noncooperative handlers is made.

FuzzAssembly ran30s,629153 executions, PASS. Benchmarks use b.Loop, benchmem,500ms/count3: equivalent manual chain391–411ns/op,592B/9alloc; preset392–406ns/op,592B/9alloc; construction2656–2715ns/op,3417B/49alloc. Fixtures/setup are outside timing; these are local diagnostic ranges, not an SLA. Source changes after fuzz only add the private bind seam and tests; final quick/stress cover them. Example JSON input additionally rejects concatenated documents; example-final.log and root-test-final.log include that change.

Offline module/minimal/composed and harness dependency guards pass with GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly. Actual graphs are measured by the generic checker (go list -deps -test, modules, graph, replaces); the preset directly depends on router and router/operations, health is transitive. No logging/backend/engine dependency is required by the preset or minimal consumer.

The example main occupies16 physical lines including its declaration and closing brace; the explicit buildWithStore helper occupies22 including its declaration and closing brace. Construction is visible, not a generic lifecycle/registry. The repeated policy/ID/recovery/operations/server assembly is now supplied by the preset. Memory storage does not replace the legacy Redis integrations.

Only preset/http.Options is promoted to MIGRADO CON RUPTURA, linked to its full-identifier migration row. Inventory check passes: MIGRADO10, MIGRADO CON RUPTURA228, PLANIFICADO587, DESCARTE APROBADO305, total1130. No HUECO or DESCARTE PROPUESTO. The ignored parity document is a local audit input, not a versioned deliverable. The guides subcommand remains L10b; it was not implemented here.

Gorelease was built from already cached golang.org/x/exp source outside project go.mod, then executed in a temporary production-source copy: `GOWORK=off GOPROXY=off /private/tmp/l8-tools/gorelease -base=none -version=v0.1.0`. Exit1: health@v0.0.0 cannot resolve offline; sibling modules are unpublished. This is E5 distribution pending, not a successful historical/API comparison. No artificial proxy/tag was created.

E1 complete: approved D58 contract/inventory/docs. E2 complete for the stated local profile. E3 complete: real HTTP handlers and loopback lifecycle, memory orders, safe error/panic responses. E4 complete: independent consumers and real composition offline. E5 attempted, blocked by unpublished local dependencies. E6 v0.1.0 already approved by D56.5; publication reserved for L21. E7 real-tag consumers deferred to L21. No published stability claimed.

Ignored logs under evidence/ are local diagnostics, not deliverables. Key logs: final-quick.log, final-stress.log, check-fuzz.log, check-bench.log, example-final.log, router-regression.log, root-*.log, related-*.log, parity-check.log, environment.log, gorelease.log. Versioned source and evidence digest manifests record hashes; commands and outcomes above remain reproducible without those logs.
