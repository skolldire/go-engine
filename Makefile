MODULE_NAME := $(shell basename $(shell git rev-parse --show-toplevel 2>/dev/null || pwd))

MODULES := $(shell ./scripts/modules.sh dirs)

.PHONY: all clean test lint lint-arch lint-deps lint-docs tidy check-modules smoke example example-e2e aws-emulator-test

## all: catalog-check lint lint-arch lint-docs check-modules check-all-modules test example
all: lint lint-arch lint-docs check-modules check-concurrency check-config check-client-deps check-client check-retry-deps check-retry check-circuitbreaker-deps check-circuitbreaker check-ratelimit-deps check-ratelimit check-resilience-deps check-resilience test example


clean:
	@for m in $(MODULES); do (cd $$m && go clean -testcache); done

## test: runs the suite of every module with the race detector
test:
	@FAILED=0; \
	for m in $(MODULES); do \
		echo "==> test $$m"; \
		(cd $$m && go test -race -count=1 ./...) || FAILED=1; \
	done; \
	[ $$FAILED -eq 0 ] || (echo ""; echo "FAIL: tests failed in one or more modules"; exit 1)

## lint: golangci-lint over every module, all sharing the root configuration
lint:
	@FAILED=0; \
	root=$$(pwd); \
	for m in $(MODULES); do \
		echo "==> lint $$m"; \
		(cd $$m && golangci-lint run --config $$root/.golangci.yml ./...) || FAILED=1; \
	done; \
	[ $$FAILED -eq 0 ] || (echo ""; echo "FAIL: lint failed in one or more modules"; exit 1)

## tidy: go mod tidy in every module, then re-sync the workspace
tidy:
	@set -e; for m in $(MODULES); do echo "==> tidy $$m"; (cd $$m && GOWORK=off go mod tidy); done
	@go work sync

COVERAGE_THRESHOLD := 80

# Independent modules that cover the former critical paths.
CRITICAL_PKGS := engine router router/errors health resilience retry

.PHONY: coverage coverage-check coverage-module

## coverage: generates coverage.out and coverage.html for the core module
coverage:
	@echo "==> Generating coverage report..."
	@go test ./engine/... -coverprofile=coverage.out -covermode=atomic
	@go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out | tail -1
	@echo "==> HTML report: coverage.html"

## coverage-check: fails if any critical package is below COVERAGE_THRESHOLD
coverage-check:
	@echo "==> Checking minimum coverage ($(COVERAGE_THRESHOLD)%)..."
	@FAILED=0; \
	for pkg in $(CRITICAL_PKGS); do \
		outfile=$$(echo $$pkg | tr '/.' '__' | tr -d '*').out; \
		targets=./$$pkg/...; \
		coverpkg=./$$pkg/...; \
		if [ -f "$$pkg/integration/go.mod" ]; then targets="$$targets ./$$pkg/integration/..."; fi; \
		if ! go test $$targets -coverpkg=$$coverpkg -coverprofile=$$outfile -covermode=atomic -count=1; then \
			printf "FAIL  %-50s (tests failed)\n" "$$pkg"; \
			FAILED=1; \
			rm -f $$outfile; \
			continue; \
		fi; \
		if [ -f "$$outfile" ]; then \
			pct=$$(go tool cover -func=$$outfile 2>/dev/null | tail -1 | awk '{gsub(/%/,""); print int($$3)}'); \
			if [ "$${pct:-0}" -lt "$(COVERAGE_THRESHOLD)" ]; then \
				printf "FAIL  %-50s %d%%\n" "$$pkg" "$$pct"; \
				FAILED=1; \
			else \
				printf "OK    %-50s %d%%\n" "$$pkg" "$$pct"; \
			fi; \
			rm -f $$outfile; \
		fi; \
	done; \
	[ $$FAILED -eq 0 ] || (echo ""; echo "FAIL: one or more packages are below $(COVERAGE_THRESHOLD)%"; exit 1)
	@echo "==> All critical packages pass $(COVERAGE_THRESHOLD)%"

## coverage-module: coverage for a specific package
## Usage: make coverage-module PKG=health
coverage-module:
	@[ -n "$(PKG)" ] || (echo "Usage: make coverage-module PKG=health"; exit 1)
	@echo "==> Coverage for ./$(PKG)/..."
	@go test ./$(PKG)/... -coverprofile=coverage_module.out -covermode=atomic -count=1
	@go tool cover -func=coverage_module.out | tail -5
	@go tool cover -html=coverage_module.out -o coverage_module.html
	@echo "==> Report: coverage_module.html"
	@rm -f coverage_module.out

## lint-docs: fails if docs or examples show an API removed in v0.30.0
lint-docs:
	@# The gate runs its own fixtures first: the first version of this script
	@# reported OK against a tree that had six stale examples in it.
	@./scripts/check-doc-apis.sh --self-test
	@./scripts/check-doc-apis.sh

## check-modules: fails if an intra-repository require would break a consumer
check-modules:
	@./scripts/check-module-versions.sh

## smoke: tests an external copy of the assembled consumer at the exact Go minimum
smoke:
	@./scripts/smoke-external-consumer.sh

## example: builds and tests the example service, the check that the library
## is still usable when someone actually implements it
example:
	@echo "==> example service"
	@cd examples/assembled-app && go build -o /dev/null . && go test ./... -count=1

.PHONY: quickstart
## quickstart: run the HTTP quickstart with a seeded AWS Emulator bucket
quickstart:
	@./scripts/test-assembled-app.sh quickstart

## example-e2e: the same, plus the container suite (needs Docker)
example-e2e:
	@./scripts/test-assembled-app.sh

## aws-emulator-test: runs the AWS integration suite in Docker
aws-emulator-test:
	@./scripts/test-assembled-app.sh aws

lint-arch:
	@go test ./scripts/modules/import-policy.go ./scripts/modules/import-policy_test.go
	@set -e; for m in $$(./scripts/modules.sh dirs --checks production); do ./scripts/check-module.sh "$$m" deps; done

## lint-deps: reports the external dependency footprint of every module
lint-deps:
	@set -e; for m in $$(./scripts/modules.sh dirs --checks production); do ./scripts/check-module.sh "$$m" deps; done
	@# Counting uses each package's real Module.Path, never a prefix of the
	@# import path. Truncating to two segments merges distinct modules that
	@# share an owner: spf13/{viper,afero,cast,pflag} collapsed into one, as did
	@# golang.org/x/{sync,sys,text} and go-chi/{chi,cors}. That heuristic
	@# under-reported the HTTP-only footprint as 13 when it is 19.
	@#
	@# $(SELF_MODULES) drops this repository's own modules and nothing else.
	@# A bare prefix would also drop a third-party module that merely started
	@# with the same string; anchoring on "/" or end-of-line cannot.
	@#
	@# No -test flag: these are the dependencies a consumer resolves, so test-only
	@# imports are deliberately out of scope. Adding -test raises the root module
	@# from 49 to 55 and answers a different question.
	@printf "%-26s %10s %10s\n" "MODULE" "PACKAGES" "MODULES"
	@for m in $(MODULES); do \
		pkgs=$$(cd $$m && go list -deps ./... 2>/dev/null | grep -E '^[a-z0-9.-]+\.[a-z]{2,}/' | grep -vcE '^github\.com/skolldire/go-engine(/|$$)'); \
		mods=$$(cd $$m && go list -deps -f '{{with .Module}}{{.Path}}{{end}}' ./... 2>/dev/null | grep -v '^$$' | grep -vE '^github\.com/skolldire/go-engine(/|$$)' | sort -u | grep -c .); \
		printf "%-26s %10s %10s\n" "$$m" "$$pkgs" "$$mods"; \
	done
.PHONY: catalog-check check-module check-all-modules
catalog-check:
	@./scripts/modules.sh validate
	@./scripts/modules.sh lint-lists
check-module:
	@./scripts/check-module.sh "$(M)" "$(or $(MODE),all)"
check-all-modules:
	@set -e; modules=$$(./scripts/modules.sh dirs --checks production); for m in $$modules; do for mode in deps consumers quick; do ./scripts/check-module.sh "$$m" "$$mode"; done; done

.PHONY: FORCE
FORCE:

check-%: FORCE
	@./scripts/modules/run-alias.sh "$@"
bench-%: FORCE
	@./scripts/modules/run-alias.sh "$@"

.PHONY: coverage-check-affected
coverage-check-affected:
	@set -e; selected=""; \
	for pkg in $(CRITICAL_PKGS); do \
		if grep -Fxq -e "$$pkg" -e "$$pkg/integration" "$(AFFECTED_MODULES)"; then selected="$$selected $$pkg"; fi; \
	done; \
	if [ -n "$$selected" ]; then $(MAKE) coverage-check CRITICAL_PKGS="$$selected"; fi
