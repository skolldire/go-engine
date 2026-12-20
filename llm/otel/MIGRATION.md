# Migration

Wrap the existing structured, turn or embedding provider with the corresponding
decorator. The application retains control of its tracer and meter.

## Unreleased

WithTokenUsage enables a positive-count token histogram on a copy of the decorator. Existing meters are unchanged by default.

Opt into Decorator.Chat for plain conversations. Error type labels now distinguish filtered, refused, truncated and unsupported outcomes. Update dashboard filters accordingly.
