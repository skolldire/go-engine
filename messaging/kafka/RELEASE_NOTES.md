# v0.1.0

Independent Kafka producer and group consumer using kafka-go. Publishes wait
for acknowledgement. Each partition stops at its first unresolved record.
Offset commits carry the current generation and member ID and require a broker
success response for that partition. Acknowledged DLQ delivery permits the
partition to continue. The consumer returns unresolved failures to its supervisor.

The adapter passed Linux arm64 race tests against Apache Kafka 3.8.0 three
times, including failed-record replay, broker offset inspection, and the
acknowledged dead-letter path. macOS arm64 checks passed with the race
detector at default, one and four processors. The topic validation fuzz
target completed 700,335 executions in 30 seconds.
