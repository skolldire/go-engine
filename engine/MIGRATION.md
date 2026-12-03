# Engine migration

The assembly path is `github.com/skolldire/go-engine/engine`. Put the
composition in the application's run function. Load explicit configuration,
construct adapters, assign results to local variables and register owned
resources in `engine.Stack`. Set a shutdown deadline independently of the
startup and run contexts. Keep dependency injection at the call site.

| Legacy identifier | Replacement |
|---|---|
| `pkg/engine.Config` | `config.Snapshot` for the application and per-adapter configuration structs |
| `pkg/engine.Config.Section` | `Snapshot.Decode` with a typed target |
| `pkg/engine.DecodeNamed` | `engine.DecodeInstance` over `<section>.instances.<name>` |
| `pkg/engine.Deps` | Supply the individual dependencies declared by each adapter |
| `pkg/engine.EachInstance` | For each name from `engine.InstanceNames`, call the provider explicitly |
| `pkg/engine.Engine` | Application run function with typed variables and `engine.Stack` |
| `pkg/engine.Engine.Close` | `stack.Close(shutdownCtx)`; repeated calls report the result of the first close |
| `pkg/engine.Engine.Component` | A local variable holding the adapter |
| `pkg/engine.Engine.ComponentNames` | Report provisioned aliases explicitly where needed |
| `pkg/engine.Engine.Config` | Retain the immutable snapshot returned by `engine.Load` |
| `pkg/engine.Engine.Context` | Pass the startup, runtime or shutdown context directly |
| `pkg/engine.Engine.Health` | Retain the health service variable constructed by the application |
| `pkg/engine.Engine.Logger` | Inject a `*slog.Logger` |
| `pkg/engine.Engine.RegisterCloser` | `stack.Defer(name, close)`; check the error |
| `pkg/engine.Engine.Router` | Retain the router variable constructed by the application |
| `pkg/engine.Engine.Run` | Run the server directly or delegate to `presets/httpapi` |
| `pkg/engine.Engine.Telemetry` | Hold the telemetry provider explicitly and inject the signals used |
| `pkg/engine.ErrProviderInit` | Check each constructor's error and wrap it with the instance context |
| `pkg/engine.Get` | Use the typed value returned by the provider |
| `pkg/engine.HealthRegistrar` | Register a checker where health is constructed |
| `pkg/engine.InstanceNames` | `engine.InstanceNames` reads the instances map |
| `pkg/engine.MustGet` | Use the local variable after checking its constructor |
| `pkg/engine.New` | Use a composition function and the shutdown stack, with optional `engine.Load` |
| `pkg/engine.NewMissingRawConfig` | Check `errors.Is(err, config.ErrSectionMissing)` after decode |
| `pkg/engine.NewRawConfig` | Supply a `config.Source` to `engine.Load` |
| `pkg/engine.Option` | Set the owning adapter's config fields explicitly |
| `pkg/engine.Provider` | Call a stateless constructor with its exact dependencies |
| `pkg/engine.RawConfig` | Use a configuration snapshot and typed section decode |
| `pkg/engine.Telemetry` | Inject a signal or middleware interface defined by its consumer |
| `pkg/engine.TelemetrySource` | Construct the telemetry provider and retain its returned signals |
| `pkg/engine.WithConfig` | Pass an existing configuration snapshot to the providers |
| `pkg/engine.WithConfigDir` | Pass an `fs.FS` to the selected configuration source |
| `pkg/engine.WithConfigFiles` | Supply configuration sources in merge order |
| `pkg/engine.WithHealth` | Construct health and mount probes through `router/operations` |
| `pkg/engine.WithHealthConfig` | Pass settings to the health constructor |
| `pkg/engine.WithLogger` | Inject a `*slog.Logger` into its consumers |
| `pkg/engine.WithMiddleware` | Register middleware on the router or the HTTP preset |
| `pkg/engine.WithProvider` | Call the provider function and retain its result |
| `pkg/engine.WithProviderFunc` | Enumerate instance names and call each provider in the application |
| `pkg/engine.WithRouter` | Build a router adapter or a `presets/httpapi` application |
| `pkg/engine.WithTelemetry` | Inject telemetry interfaces or middleware where used |
| `cap:engine.provider-per-section` | A provider calls `DecodeInstance` for the requested service and alias |
| `cap:engine.typed-retrieval` | Constructor returns a typed value to its caller |
| `cap:engine.lifo-close` | `Stack.Close` invokes owned callbacks in LIFO order with a shared shutdown context |
| `cap:engine.unwind-on-failure` | Defer stack closure before building owned resources, then check each constructor's error |
| `cap:engine.duplicate-component` | Local Go identifiers encode the wiring; configuration keys still identify named instances |
| `cap:engine.single-use-provider` | A stateless provider can create independent resources on each call |
| `cap:engine.component-names` | Read configured aliases with `InstanceNames`, and retain the aliases actually built if needed |
