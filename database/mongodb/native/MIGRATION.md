# Migrate the MongoDB adapter

Import `github.com/skolldire/go-engine/database/mongodb/native`. Assemble a configured client in your application. Use `Native()` for native commands.

| Legacy identifier | Status | Migration |
|---|---|---|
| `database/mongodb/pkg/database/mongodb.Config` | Migration with API changes | Start from `DefaultConfig()`, set URI and Database, and choose TLS and authentication in the URI. |
| `database/mongodb/pkg/database/mongodb.DefaultTimeout` | Migration with API changes | Configure ConnectTimeout and OperationTimeout separately. Defaults are 5 and 10 seconds. |
| `database/mongodb/pkg/database/mongodb.ErrConnection` | Migration with API changes | Check the underlying SDK connection or context error after Ping or a command. |
| `database/mongodb/pkg/database/mongodb.ErrInvalidInput` | Migration with API changes | Check `ErrInvalidConfig` for configuration. Native operations return their own errors. |
| `database/mongodb/pkg/database/mongodb.ErrNotFound` | Migration with API changes | Match `mongo.ErrNoDocuments` from FindOne. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient` | Migration with API changes | Use the adapter `Client`, and `Native()` to access the SDK. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.Disconnect` | Migration with API changes | `client.Disconnect(ctx)` closes an owned client. Borrowed SDK clients remain caller-owned. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.EnableLogging` | Discarded | Attach caller-owned slog or an explicit decorator at the application boundary. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.GetCollection` | Migration with API changes | `client.Collection(name)` returns a native collection handle. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.GetDatabase` | Migration with API changes | `client.Database()` returns the configured database handle. |
| `database/mongodb/pkg/database/mongodb.MongoDBClient.Ping` | Migration with API changes | `client.Ping(ctx)` can be registered with health.CheckerFunc. |
| `database/mongodb/pkg/database/mongodb.NewClient` | Migration with API changes | `Open(ctx, cfg, Dependencies{})`. Call Ping explicitly for a startup connectivity check. |
| `database/mongodb/pkg/database/mongodb.Service` | Migration with API changes | Declare a narrow interface in the consumer. Inject the native database or collection when useful. |
