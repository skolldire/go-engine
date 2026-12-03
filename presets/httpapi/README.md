# httpapi — experimental

D58 version2 assembles frozen API and isolated operations handlers without engine, environment lookup or external resource ownership. Construct DefaultConfig, explicitly set Router.AllowedHosts/Server.Listen and, when enabled, OperationsRouter.AllowedHosts/OperationsServer.Listen. Supply Routes, borrowed Health and mandatory OnPanic when recovery is enabled. New performs no network or handler/health/ID callbacks; caller middleware factories execute synchronously and their panics propagate.

API order: host/proxy/CORS policy → request ID → recovery → cooperative request timeout → caller middleware → route. Operations uses only its own policy and middleware. There is no implicit authentication, logging, compression or telemetry. Recovery sees the request ID but cannot cover failures before its position or replace committed responses. ErrAbortHandler propagates. A timeout only cancels context, never writes504.

Defaults: operations/health/ping enabled, pprof off; request ID enabled, incoming IDs untrusted, header X-Request-ID; recovery enabled; request timeout0. Server defaults come from router, operations write timeout45s; listeners/allowlists remain required. Zero write timeout means unlimited and passes cross-budget validation. Positive write timeout must exceed API request timeout or profiling duration as applicable. Disabled operations fields/dependencies are ignored.

Config.Validate delegates tool validation in field order, then request-ID/timeout and cross-budgets. New validates dependencies and every route before factories. ConfigError wraps ErrInvalidConfig and delegated errors remain accessible. Configuration and slices are copied; handlers/callbacks/resources are borrowed. Getter server configurations are values. Handler exposes no mutable mux.

Run opens both listeners before serving, closes the first if the second bind fails, cancels/drains both on failure and joins causes. RunListeners transfers ownership even for invalid/repeated calls; never reuse transferred listeners. Nil ctx/listener mismatch is ErrInvalidCall. Invalid arguments do not consume the execution slot; valid attempted startup does. Subsequent execution returns ErrAlreadyStarted. A canceled valid call closes supplied listeners without serving. A private bind-function seam tests second-bind rollback without racing for a freed port. No signal handling, hooks or external resource close. Noncooperative borrowed handlers cannot be forcibly terminated; server deadlines and callback cooperation remain meaningful limitations.

Manual serving is also supported: pass Handler/OperationsHandler and their server-value getters to router.ServeListener, coordinating cancellation in your application. Run provides that coordination when desired. Signal.NotifyContext belongs to main. After Run returns, close resources you own; never close borrowed stdout/loggers merely because HTTP stopped.

See the independent minimal/composed consumers and examples/standalone/app-http. The example uses memory orders, caller-owned health/logging/error responses, no drivers or legacy packages. OnPanic must publish only a generic problem and handle writer failures without a second response. D56.7 instrumentation remains an explicit ecosystem otelhttp recipe. Version0.1.0 is approved by D56.5, publication/E7 remain L21.

The local functional validation is complete for the documented macOS ARM64 profile. See RELEASE_NOTES.md for commands, results and distribution limitations; publication remains L21.


For caller-managed serving, create the listener yourself and pass the handler and
configuration together (operations can be served independently the same way):

```go
ln, err := net.Listen("tcp", app.ServerConfig().Listen)
if err != nil {
    return err
}
return router.ServeListener(ctx, app.ServerConfig(), ln, app.Handler())
```

This single-server recipe leaves coordination of multiple servers to the caller;
use Run or RunListeners for the preset's two-server coordination. Build the
application before opening listeners so construction failures own no I/O.

### Request body limit

`DefaultConfig` caps API request bodies at 16 MiB. Set `MaxBodyBytes` to the
application limit or zero to disable it. A declared oversized body receives
HTTP 413 before the handler runs. For streamed bodies, handle
`*http.MaxBytesError` from the reader as HTTP 413 before writing a response.
The separately configured operations handler does not use this limit.
