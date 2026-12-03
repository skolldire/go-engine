# Kafka provider migration

Read the service's instances map with an explicit snapshot. Apply
`tools/confmigrate` to convert the shape of the legacy list or singleton.
Pass the resulting client into caller-owned interfaces and use
`engine.Stack` for shutdown.

| Legacy identifier | Replacement |
|---|---|
| `messaging/provider/kafka.ConfigKey` | `ConfigKey` selects the new `kafka.instances` layout |
| `messaging/provider/kafka.From` | The typed value returned by `New` |
| `messaging/provider/kafka.New` | `New(snapshot, name, deps)` returns the adapter |
| `messaging/provider/kafka.Provider` | Stateless `New` function |
| `messaging/provider/kafka.Provider.Close` | Register the client's `Close` with the application stack |
| `messaging/provider/kafka.Provider.ConfigKey` | `ConfigKey` |
| `messaging/provider/kafka.Provider.Init` | `New(snapshot, name, deps)` |
| `messaging/provider/kafka.Provider.Name` | The caller's alias and variable name |
| `cap:yaml.kafka` | `kafka.instances.default` after structural conversion, then adapt fields according to [Kafka migration](../../../messaging/kafka/MIGRATION.md) |
