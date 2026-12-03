# Verified Permissions builder provider

```yaml
aws:
  verifiedpermissions:
    instances:
      orders:
        policy_store_id: your-policy-store-id
```

```go
client, err := verifiedpermissions.Open(ctx, snapshot, session, verifiedpermissions.Config{Instance: "orders"}, adapter.Dependencies{})
```

The provider selects and validates a policy store from the configuration
snapshot. The application supplies the authenticated principal and enforces
the decision.
