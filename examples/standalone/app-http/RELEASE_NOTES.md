# L8 application harness acceptance

D58 approved. This harness assembles real httpapi, health, logging and router/errors with an in-memory order store; it does not migrate the legacy Redis integrations. No engine or generic lifecycle registry.

Executed on macOS ARM64, Go1.27.4: GOWORK=off go test -race -count=5 ./..., go vet ./..., lint, catalog dependency guard and root make test. Actual loopback listeners use ephemeral ports and context-controlled drainage; response tests use ResponseRecorder. Concatenated input JSON is rejected. Public errors/panics are generic, with explicit request ID. No external service used.

main has16 physical lines including declaration/closing brace; buildWithStore has22. The helper shows construction explicitly. Stdout is borrowed, the memory store owns no closeable resource. Platform/commands/results and distribution limitations are detailed in ../../../presets/httpapi/RELEASE_NOTES.md (repository root: presets/httpapi/RELEASE_NOTES.md). This harness is not a published module. No commit, push or tags.
