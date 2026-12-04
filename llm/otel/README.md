# OpenTelemetry for LLMs

Pass a tracer and optional meter to `llmotel.New` and decorate the
structured, turn or embedding port separately. The decorator instruments
provider and model, operation duration, reported usage and completion reason.
It records first-chunk latency for streamed turns. It never records input
or output content or error messages.

Attributes use the GenAI conventions in OpenTelemetry Go semconv v1.41.0.
