# v0.1.0

Independent client and server on grpc-go v1.85.0. Verified TLS with explicit
plaintext opt-in, bounded client readiness and unary calls, native gRPC
options and service registration, and bounded concurrent shutdown.

See MIGRATION.md for legacy identifiers and behavior changes. The module
uses explicit composition. Engine providers are tracked in L20.

Local Go 1.27.4 macOS ARM64 qualification includes race tests with ten repeats,
vet, lint and both standalone examples. Loopback coverage includes verified TLS,
clean shutdown, forced shutdown under concurrent deadlines and cancellation of
Serve with an in-flight handler. The standard goroutineleak profile passed.
Client configuration ran 30 seconds of fuzzing with 414,045 executions.
