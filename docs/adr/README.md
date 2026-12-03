# Architecture decision records

These records describe the architecture of the independent Go modules.

| ADR | Decision |
| --- | --- |
| [0002](0002-independent-modules.md) | Compose independent modules using typed dependencies |
| [0003](0003-explicit-configuration.md) | Separate configuration loading from resource construction |
| [0004](0004-sql-transactions-and-delivery.md) | Own transactions explicitly and deliver durable events after commit |
| [0005](0005-retries-and-telemetry.md) | Compose retry policy and telemetry around I/O |
| [0006](0006-aws-service-adapters.md) | Expose typed Go APIs for individual AWS services |
| [0007](0007-independent-versioning.md) | Version and qualify each module independently |
