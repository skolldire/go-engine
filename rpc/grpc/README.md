# rpc/grpc

An independent module for native gRPC clients and servers. Import
`github.com/skolldire/go-engine/rpc/grpc/client` or
`github.com/skolldire/go-engine/rpc/grpc/server`. It uses grpc-go v1.85.0.

Start with `DefaultConfig()` and set the client `Target` or server `Listen`.
Both default to TLS 1.2 or newer, 4 MiB receive/send limits and explicit
`Validate()` errors. Set certificate and key paths for a TLS server. Client
verification uses the system trust store or an explicit CA bundle. A server
CA bundle requires clients to present a verified certificate. Use
`TLS.Mode = "insecure"` for plaintext on a trusted development connection.

## Client

```go
cfg := client.DefaultConfig()
cfg.Target = "dns:///orders.example:443"
c, err := client.Open(ctx, cfg, client.Dependencies{})
if err != nil { return err }
defer c.Close()
```

`WaitForReady` opts into a startup connection check capped by
`ConnectTimeout`, five seconds by default. `Invoke` applies `CallTimeout`
to unary calls. Generated stubs and streaming use `Connection()` and
the caller supplies their context deadline. Use outbound gRPC metadata for
headers and inject native interceptors through `Dependencies.Options`.

## Server

Create with `server.New(cfg, deps)`, call `Register` with generated
registration functions and run `Serve(ctx)`. Serve binds and blocks until
shutdown or listener failure. `Address()` returns the address after bind,
including an ephemeral port when the configuration requests port zero.

Cancel the Serve context for a graceful drain of up to 15 seconds by
default, or call `Shutdown(ctx)` directly. Concurrent shutdown callers
share a drain with independent deadlines. A caller reaching its deadline
initiates a single forced stop. `errors.Is(err, server.ErrForcedShutdown)`
identifies forced shutdown. RPCs may be interrupted. Handlers must honor
their contexts to release their own resources. Construct a new server to
serve again. Enable reflection explicitly in registration if appropriate.

Standalone minimal and composed examples are under
`examples/standalone/rpc/grpc` in the repository.

## Behavior notes

Native server options can make `Stop` wait for user handlers. The caller's shutdown deadline is applied independently of the native drain. Concurrent callers share one drain, and each of them observes its own deadline.
