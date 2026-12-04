# Public contracts

The module README documents its exported API, defaults, error behavior and
resource ownership. Use the [contract index](contract-index.md) to find it.

## Configuration and validation

Use a module’s own typed configuration. Start with its `DefaultConfig` when
available, apply the settings you want, then validate before opening resources.
The module defines what a zero value means and reports invalid fields through
its configuration error.

File, environment and remote configuration are optional. The config loader merges
explicit sources in order, with later values taking precedence. Decode into a
value seeded with defaults. Unspecified fields retain their defaults, explicit
zero and false values are preserved, and a failed decode leaves the target intact.
The application chooses where to load configuration and resolve references.

## Construction, ownership and shutdown

Use the constructor appropriate for the resource. `New` typically builds a
client or value locally. `Open` may connect to a dependency and uses the startup
context. `Run` and `Serve` use the context for the lifetime of the worker or
server. Consult the module contract for exceptions, such as locally managed
workers and pools.

Pass dependencies explicitly to use cases and adapters. The caller owns resources
it opens unless the constructor documents a transfer. For assembled applications,
register owned resources in `engine.Stack` to close them in reverse order.
Providers select typed configuration by instance name and return typed values.

## Errors, retries and observability

Use `errors.Is` and `errors.As` to inspect documented errors and their causes.
The caller chooses which operations to retry and owns the retry budget. Use a
module’s middleware or decorator to add logging, metrics or tracing around I/O.
The application supplies its logger and propagation policy. When a message
crosses a broker or outbox, carry trace context through the transport’s documented
headers or message envelope.

## SQL and durable messaging

The SQL adapters cover PostgreSQL, MySQL, MariaDB and SQLite. Pass the
transaction explicitly to repositories that participate in the same atomic
change. Use the caller’s context for cancelable operations. Reconcile an
unknown commit outcome before attempting the transaction again.

Apply schemas explicitly. Persist an outbox event in the business transaction,
then publish it through a relay after commit. Use inbox processing to handle
redelivery and idempotency keys to replay stable request results. Broker
acknowledgements follow successful handling; the transport README describes
failure, retry and redrive behavior.

## AWS adapters

Use a loaded AWS session and a service-specific typed configuration. The
session supplies region, credentials and endpoint settings. Adapters accept
plain Go values and offer typed JSON helpers where useful. Each service
documents how it resolves resource names, maps errors and handles pagination.
When provided, `Raw()` offers access to the native SDK for advanced operations.

Use the service’s test doubles for application unit tests and AWS Emulator for
supported integration flows.
