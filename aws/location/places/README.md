# Amazon Location Places V2

Geocode a street address or reverse geocode a coordinate using typed results.

```go
client, err := places.New(session, places.Config{Countries: []string{"USA"}, MaxResults: 5}, places.Dependencies{})
if err != nil { return err }
matches, err := client.Geocode(ctx, places.GeocodeQuery{Text: "400 Broad St, Seattle"})
```

Pass a result's `Position` to `ReverseGeocode` to find nearby places. The
adapter translates AWS coordinate arrays to named latitude and longitude
fields. Results keep the service's order and include structured address
fields. A query with no matches returns an empty slice.

The profile country filter applies to forward queries. A nonempty query
filter overrides it. Results use the service's default single-use setting for
interactive lookups. The caller supplies the AWS session.

For unit tests, use [`placestest.Geocoder`](placestest/fake.go) and supply callbacks for the operations under test.
