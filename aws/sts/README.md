# AWS STS

Derive a session for an IAM role and pass it to S3 or another AWS adapter.

```go
source, err := core.Load(ctx, core.DefaultConfig())
if err != nil { return err }
session, err := sts.AssumeRole(ctx, source, sts.Config{RoleARN: roleARN})
```

`AssumeRole` validates configuration and requests credentials at startup. The
derived session retains the source region, endpoint and timeout. Its cache
refreshes on demand before expiration and shares the refresh across concurrent
callers. The source session remains available for other clients. Pass the derived
session to the adapter at construction time so requests use its renewed credentials.

The default session name is `go-engine` and the default duration is one hour.
Set `ExternalID` when the role trust policy requires it. The role and caller must
have the applicable IAM permissions, and AWS enforces the session duration
permitted by the role.

For unit tests, use [`ststest.Assumer`](ststest/fake.go) and supply callbacks for the operations under test.
