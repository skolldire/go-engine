# Receipt pipeline

Provision an S3 bucket, a dedicated standard SQS queue, and a DynamoDB table
with string keys `PK` and `SK`. Set their names in `app.yaml`, then run
`GOWORK=off go run . receipt.pdf`. For AWS Emulator, set the AWS session
endpoint and use its CA and credential files. The same CA must be in the
HTTP uploader's trust store for the signed PUT.

The uploader verifies the digest while confirming the direct S3 PUT. The
program atomically records the state and pending event, publishes to SQS
and opens the confirmed version or ETag before processing. It commits the
document and inbox marker before deliberately returning one handler failure.
On redelivery, it acknowledges the committed state and reads it by ID.

The default extraction and classification fixtures exercise the pipeline
with deterministic data. Select `extractor: textract` with a versioned bucket
for real extraction. Select `backend: bedrock` and set `model`, or use
`backend: openai` and set the Chat Completions endpoint. The OpenAI adapter
reads an optional `OPENAI_API_KEY` from the process environment.
