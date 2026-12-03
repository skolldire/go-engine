# Amazon Verified Permissions

Evaluate a Cedar policy against an application action with plain Go types.

```go
client, err := verifiedpermissions.New(session, verifiedpermissions.Config{PolicyStoreID: storeID}, verifiedpermissions.Dependencies{})
if err != nil { return err }
decision, err := client.IsAuthorized(ctx, request)
if err != nil || decision != verifiedpermissions.Allow { return errForbidden }
```

Supply a principal, action and resource. Entity attributes and context in this
adapter are string maps. Entities can also reference parents for group policies.
Use IDs and attributes from verified identities and trusted application data.

A Cedar denial returns `Deny, nil`. A service failure or policy evaluation
error returns `Deny` and an error. The caller owns enforcement and provisioning
of the policy store and policies. `Raw()` exposes the SDK for administrative use.

For unit tests, use [`verifiedpermissionstest.Authorizer`](verifiedpermissionstest/fake.go) and supply callbacks for the operations under test.
