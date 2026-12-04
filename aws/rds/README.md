# RDS IAM authentication

Generate a database authentication token from the current AWS session.

```go
signer, err := rds.New(session, rds.Config{Host: host, Port: 5432, Username: user})
token, err := signer.Token(ctx)
```

Check each error before continuing. Set the AWS session region to the DB
instance region. Use the database's published RDS endpoint for the signed
authority. Treat the token as a password and request it when the driver
opens a physical connection.

For PostgreSQL, use the [RDS builder provider](../../engine/providers/aws/rds).
It plugs the signer into the connection pool and requires full TLS
verification. Enable IAM database authentication, grant the PostgreSQL role
`rds_iam`, and grant the application's AWS identity `rds-db:connect` for
the DB user.

## Behavior notes

SigV4 signs an empty path as `/`. The generated token writes that path explicitly (`host:port/?...`), because some PostgreSQL servers require it in the token.

For unit tests, use [`rdstest.Signer`](rdstest/fake.go) and supply callbacks for the operations under test.
