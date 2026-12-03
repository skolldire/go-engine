# RabbitMQ provider migration

Read the service's instances map with an explicit snapshot. Apply
`tools/confmigrate` to convert the shape of the legacy list or singleton.
Pass the resulting client into caller-owned interfaces and use
`engine.Stack` for shutdown.

| Legacy identifier | Replacement |
|---|---|
| `messaging/provider/rabbitmq.ConfigKey` | `ConfigKey` selects the new `rabbitmq.instances` layout |
| `messaging/provider/rabbitmq.From` | The typed value returned by `New` |
| `messaging/provider/rabbitmq.New` | `New(snapshot, name, deps)` returns the adapter |
| `messaging/provider/rabbitmq.Provider` | Stateless `New` function |
| `messaging/provider/rabbitmq.Provider.Close` | Register the client's `Close` with the application stack |
| `messaging/provider/rabbitmq.Provider.ConfigKey` | `ConfigKey` |
| `messaging/provider/rabbitmq.Provider.Init` | `New(snapshot, name, deps)` |
| `messaging/provider/rabbitmq.Provider.Name` | The caller's alias and variable name |
| `cap:yaml.rabbitmq_clients` | `rabbitmq.instances.<name>` after structural conversion, then adapt fields according to [RabbitMQ migration](../../../messaging/rabbitmq/MIGRATION.md) |
