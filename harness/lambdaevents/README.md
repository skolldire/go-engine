# Lambda integration harness

Run `make aws-emulator-test` from the repository root to verify AWS delivery,
event source mappings and partial acknowledgements. The OpenTelemetry SDK
and AWS provisioning clients used by these tests are declared here.

`GOWORK=off go test -race ./...` also runs the trace contract locally.

## API Gateway qualification

AWS Emulator 1.0.1046 delivered an API Gateway REST Lambda proxy request
with repeated query values to a Python 3.13 Lambda. The HTTP client received
200 and the invocation contained both values in `multiValueQueryStringParameters`.

The same emulator opened an API Gateway WebSocket on the dedicated socket
announced by `ApiEndpoint`. A TLS client connected, sent an `echo` message
with `order-42`, received the Lambda route response, and closed normally.
CloudWatch Logs recorded `CONNECT`, `MESSAGE` and `DISCONNECT` for the
same connection ID. The service endpoint redirects upgrades to that
dedicated socket. Run the client in the emulator's network namespace when
Docker exposes only the main service port.

The captured REST and WebSocket events also passed through the Go
`lambdaevents.Router` locally. The emulated Lambda service rejected the
`provided.al2023` runtime with `InvalidRuntimeException`, so the deployed
gateway test used a Python handler to record events. The Go adapter was
qualified by replaying those actual envelopes, outside the emulated Lambda
runtime.
