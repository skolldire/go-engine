# AWS AppSync Events

Publish a Go value over HTTP to an existing AppSync Event API.

```go
client, err := events.New[OrderSaved](session, events.Config{Endpoint: endpoint}, events.Dependencies{})
if err != nil { return err }
return client.Publish(ctx, "/orders/42", OrderSaved{ID: "42"})
```

Supply the HTTP origin of the Event API. The publisher uses the AWS credentials
in the supplied session and checks AppSync's per-event acknowledgement. Use IAM
with `appsync:EventPublish` on the target namespace. Channel paths begin with
the namespace and accept up to five concrete segments.

Provision the API and namespace before use. The application chooses the channel,
event schema, and subscription authorization. Each call sends one JSON event.

For unit tests, use [`eventstest.Publisher`](eventstest/fake.go) and supply callbacks for the operations under test.
