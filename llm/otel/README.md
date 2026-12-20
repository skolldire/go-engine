# OpenTelemetry for LLMs

Pass a tracer and optional meter to `llmotel.New` and decorate the
structured, turn or embedding port separately. The decorator instruments
provider and model, operation duration, reported usage and completion reason.
It records first-chunk latency for streamed turns. It never records input
or output content or error messages.

Attributes use the GenAI conventions in OpenTelemetry Go semconv v1.41.0.

Use `decorator.Chat(provider)` for plain chat and text streaming. The
first nonempty callback records first-chunk latency. Absent usage emits
no token attributes. A span covers one decorated call. Counting physical
sends requires transport instrumentation. Avoid summing token usage across
nested decorators for the same response.

Use `instrumented, err := decorator.WithTokenUsage(meter)` to enable the
GenAI client token usage histogram on a copy. Wrap one provider boundary.
Each reported positive input or output count is recorded once per call
with the corresponding token type. No total is added. The neutral usage
struct cannot distinguish an omitted component from a zero, so neither
produces a histogram sample. This metric excludes pricing, estimates,
reservations and invoice reconciliation. It cannot see hidden SDK retries.
