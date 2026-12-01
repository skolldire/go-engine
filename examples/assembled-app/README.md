# Assembled orders service

Run a local Redis and LocalStack SQS, create the `orders` queue, and set
`AWS_ACCESS_KEY_ID=test` and `AWS_SECRET_ACCESS_KEY=test`. Start the service
with `go run .` from this directory. Use `PUT /orders/42` with a JSON body,
then read with `GET /orders/42`.

The main function loads one snapshot and uses an explicit engine.Stack for
resource ownership. Composition supplies SQLite, Redis, the named SQS queue,
OpenTelemetry middleware and the HTTP preset. The example illustrates
independent SQL, Redis and SQS operations. Production code that needs atomic
persistence and notification should enqueue to an outbox in the SQL transaction.
