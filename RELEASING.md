# Releases and repository modules

## Catalog and daily verification

modules.tsv is the only maintained inventory. Columns are dir, path, kind, track,
version, checks, deps and emulator, separated by tabs. `deps` is the dependency boundary
(`stdlib`, or the catalog dirs and external module paths the module may
import). Imports, graph and replaces are checked against it; there are no
per-module allowlist files. `modules.sh table` renders its live table;
`matrix` emits one JSON line decoded in the harness by Go encoding/json.

```sh
./scripts/modules.sh validate
./scripts/modules.sh lint-lists
./scripts/modules.sh table
make check-module M=config/viper MODE=quick
make check-all-modules
make all
```

The workspace and catalog contain the same set of modules. Use the live table
above to inspect current versions and test coverage. Register modules using the
[registration guide](scripts/modules/README.md).

The `emulator` column selects integration suites. Run `make aws-emulator-test`
for modules tested against AWS Emulator and `make example-e2e` for the assembled
application, which also uses Redis. CI and local verification derive module
lists from the catalog.

Qualification evidence is kept outside the checkout in
`../go-engine-qualification/`. The concurrency release verifier uses the
archived manifest or an explicit `CONCURRENCY_RELEASE_MANIFEST`.

## Tracks, approval and release planning

- coordinated: approved shared version from the catalog; sibling requirements must match the
  catalog. Strict preflight requires a version above the newest root release.
- independent: requires an explicit approved row/version. References to released
  siblings match their individual catalog versions. Publish base modules before consumers.
- unreleased: version `-`, never selected for tagging. Sibling unreleased
  requirements may be v0.0.0 only with a correct relative replace. This is a
  valid development state, not an installable published release.
- none: nonpublished harness, version `-`.

Publishable tracks cannot require unreleased modules. Placeholders no longer
break make all merely because unrelated unreleased modules exist; they remain
forbidden for publishable requirements. Unknown in-repository sibling module
paths are rejected. External dependencies are unaffected by version syncing.

```sh
./scripts/check-module-versions.sh         # strict, before any tag
./scripts/release-plan.sh                  # print only coordinated tags
./scripts/release-plan.sh --track independent # print approved independent tags only
# After a separately approved coordinated version change:
./scripts/sync-module-versions.sh vX.Y.Z
```

sync updates only coordinated rows and requires from coordinated owners to
coordinated targets. It does not alter unreleased/independent/harness go.mod,
replace or exclude directives. It does not approve or publish anything.

The approved dry-run-only clarification `--allow-current` validates an already
created coordinated tag set at HEAD. The default remains strictly ahead. The
real workflow never uses this exception. All tagging dry runs occur in a
remote-free disposable clone, which is removed on exit. No tag is created,
moved or deleted in the real repository by these verification commands.


## Pull request validation

Unit and integration tests on pull requests use the changed paths and the
reverse dependency graph of tracked Go modules. The selector compares the PR
base SHA with the checked-out merge result and includes standalone consumers
and harnesses. Version-only catalog changes select the listed modules, and new workspace
checksums select consumers in the Go dependency graph. Changes to catalog
structure, workspace configuration or CI scripts select the full validation,
as do removed, replaced or unattributed checksums and graph resolution failures.
The selected unit tests run once with the race detector. Lint and vulnerability
scanning retain their repository-wide scope.

Post-merge workflows run full validation. PR results do not satisfy the
release gate.

To run all four validation workflows manually, open **Actions → Full
Validation → Run workflow**, select the target branch in **Use workflow
from**, and start the run. This uses the selected branch's commit for all
four workflows. Manual validation runs are excluded from release gating,
which only accepts post-merge push runs on master.

## Automatic module releases

Merging a pull request into `master` starts post-merge validation. The version
workflow confirms that the validated SHA is the result of that pull request
merge. It then waits for CI Pipeline, Lint Code, Integration Tests and
Makefile CI to pass for that merge result on `master` before reading the
approved independent versions from `modules.tsv`. Direct pushes do not
qualify for module releases. It publishes module
tags in dependency order and creates a GitHub Release for each tag using that
module's release notes when present. Each newly created GitHub Release becomes
the repository's Latest release. Running it again can complete a missing
release for an existing tag.
