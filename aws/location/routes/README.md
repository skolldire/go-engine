# Amazon Location Routes V2

Get a point-to-point distance and duration with named WGS 84 coordinates.

```go
client, err := routes.New(session, routes.Config{Origin: &depot}, routes.Dependencies{})
if err != nil { return err }
estimate, err := client.Calculate(ctx, routes.Request{Destination: destination})
```

The result contains meters and seconds from the service's primary route. The
default travel mode is `Car`. You can provide an origin in the request
instead of setting a client default. The adapter validates coordinates and
converts them to AWS longitude-first arrays. An empty route list returns
`core.ErrNotFound`.

For unit tests, use [`routestest.Calculator`](routestest/fake.go) and supply callbacks for the operations under test.
