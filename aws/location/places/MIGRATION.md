# Migration

| Previous integration | Replacement |
| --- | --- |
| SDK `Geocode` with an address query | Call `Client.Geocode` with a `GeocodeQuery`. |
| SDK `ReverseGeocode` with an array of coordinates | Call `Client.ReverseGeocode` with a named `Position`. |
