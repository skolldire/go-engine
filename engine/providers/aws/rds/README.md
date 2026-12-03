# RDS PostgreSQL provider

`Open` selects a PostgreSQL entry under `sql.instances`, opens the pool and
checks connectivity. It requires `tls_mode: verify-full`. Pass a trusted RDS
CA bundle through `postgres.Dependencies.TLSConfig` when the CA is outside the
system trust store. Omit the password and supply the AWS session in the
database's region.

The [composed builder example](../../../../examples/standalone/engine/providers/aws/rds/composed)
loads a YAML file and opens the pool through `engine.Stack`. To run it from
that directory, set `RDS_POSTGRES_CONFIG` to the config path,
`RDS_CA_BUNDLE` to the DB certificate bundle and `AWS_REGION` to the region.
Use the AWS SDK's usual credential chain.

```yaml
sql:
  instances:
    rds:
      backend: postgres
      host: orders.example.us-east-1.rds.amazonaws.com
      port: 5432
      database: orders
      username: app_user
      tls_mode: verify-full
```

`make example-e2e` provisions a disposable IAM-enabled PostgreSQL instance
in AWS Emulator. Its pool opens two connections, reuses one, then opens a
replacement. The test verifies the PostgreSQL login and counts the signing
calls.
