# Durable DynamoDB processing

Provision a DynamoDB table with string PK and SK. Stage commits state and an outbox item atomically. DispatchPage accepts one aggregate and an outbox.Publisher. Delivery is at least once since publishing and acknowledging are separate operations. ApplyOnce commits state and an inbox marker atomically. The application schedules aggregate discovery and retention.
