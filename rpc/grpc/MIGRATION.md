# Migrate legacy gRPC

Construct and close each connection in application code. Register generated
services before calling blocking `Serve`. A provider can assemble both from
named configuration; see the engine provider migration when available.

| Legacy identifier | Destination | Migration |
|---|---|---|
| `messaging/pkg/integration/grpc.Cliente` | `client.Client` | Construct with `Open`. Inject middleware through native options or wrap calls at composition. |
| `messaging/pkg/integration/grpc.Cliente.CheckConnection` | `Connection().GetState()` | Read grpc-go connectivity state from the borrowed connection. |
| `messaging/pkg/integration/grpc.Cliente.Close` | `Client.Close` | Close the connection at its ownership boundary. |
| `messaging/pkg/integration/grpc.Cliente.GetConnection` | `Client.Connection` | Pass the borrowed connection to generated stubs. |
| `messaging/pkg/integration/grpc.Cliente.InvokeRPC` | `Client.Invoke` | Pass method name, request, and response pointer. Add middleware in composition. |
| `messaging/pkg/integration/grpc.Cliente.WithHeaders` | `metadata.NewOutgoingContext(ctx, metadata.New(headers))` | Use grpc-go metadata. |
| `messaging/pkg/integration/grpc.Cliente.WithLogging` | Caller interceptor or decorator | Approved discard of runtime switch. Configure logging at construction. |
| `messaging/pkg/integration/grpc.Cliente.WithMetadata` | `metadata.NewOutgoingContext` | Use grpc-go metadata. |
| `messaging/pkg/integration/grpc.Config` | `client.Config` | Split legacy timeout into connect and call timeout. Configure TLS explicitly. |
| `messaging/pkg/integration/grpc.DefaultTimeout` | `client.DefaultConfig` | Startup and unary call default independently to five seconds. |
| `messaging/pkg/integration/grpc.ErrConnection` | `client.ErrConnection` | Match the replacement sentinel with `errors.Is`. |
| `messaging/pkg/integration/grpc.ErrTimeoutConnect` | `client.ErrTimeoutConnect` | Match the replacement when the readiness deadline expires. Canceled startup returns the cancellation. |
| `messaging/pkg/integration/grpc.NewClient` | `client.Open` | Provide configuration and native dial options. A lazy client connects on its first RPC. |
| `messaging/pkg/integration/grpc.Service` | `*client.Client` | Define an interface where consumed or inject generated stubs. |
| `messaging/pkg/integration/grpc.TLSConfig` | `client.TLSConfig` | Default verifies TLS. Select `insecure` explicitly for plaintext connections. |
| `messaging/pkg/server/grpc.Config` | `server.Config` | Use `Listen` with host and port, explicit TLS settings and independent limits. |
| `messaging/pkg/server/grpc.DefaultShutdownTimeout` | `server.DefaultShutdownTimeout` | Default changes from 30 to 15 seconds. |
| `messaging/pkg/server/grpc.ErrAlreadyStarted` | `server.ErrAlreadyStarted` | Match the replacement sentinel for a second Serve or registration after serving. |
| `messaging/pkg/server/grpc.ErrForcedShutdown` | `server.ErrForcedShutdown` | Match the replacement sentinel for a forced drain. |
| `messaging/pkg/server/grpc.ErrServerStopped` | `server.ErrServerStopped` | Match the replacement sentinel once shutdown starts. |
| `messaging/pkg/server/grpc.NewServer` | `server.New` | Handle config errors at construction. Register reflection explicitly if needed. |
| `messaging/pkg/server/grpc.Service` | `*server.Server` | RegisterService becomes Register, Start becomes blocking Serve, Stop becomes Shutdown. Address remains available after bind. |
| `cap:grpc.bounded-shutdown` | `Server.Shutdown` and `Server.Serve` | Each caller is bounded by its context and the configured cap. Serve starts a fresh drain when its context is canceled. Forced shutdown is reported and drops connections without waiting indefinitely for handlers. |
