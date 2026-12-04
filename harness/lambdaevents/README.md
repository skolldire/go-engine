# Lambda integration harness

Run `make aws-emulator-test` from the repository root to verify AWS delivery,
event source mappings and partial acknowledgements. The OpenTelemetry SDK
and AWS provisioning clients used by these tests are declared here.

`GOWORK=off go test -race ./...` also runs the trace contract locally.
