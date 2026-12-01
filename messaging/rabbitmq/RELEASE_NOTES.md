# v0.1.0

Independent RabbitMQ client with mandatory persistent publishing, confirms,
bounded network operations and manual acknowledgements. Handler failure or
panic applies the configured requeue or dead-letter disposition before returning.
Consumer and publisher connections are separate.

The adapter passed Linux arm64 race tests against RabbitMQ 3 three times,
including unroutable delivery, positive confirmation, and dead-letter
routing after a recovered panic. macOS arm64 checks passed with the race
detector at default, one and four processors. The URL validation fuzz target
completed 963,381 executions in 30 seconds.
