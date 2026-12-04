# PR title

Complete the AWS AI platform and portable Lambda event adapters

- Base branch `master`
- Head branch `feature/AI-improve`

## Summary

- Expand the neutral LLM contracts with structured usage, multimodal turns,
  tool requests and streaming. Add provider adapters and GenAI telemetry.
- Add Bedrock Guardrails, Knowledge Bases and Agents Classic clients. Extend
  Textract, Comprehend, Rekognition, Transcribe and SageMaker.
- Add verified S3 reads, DynamoDB pages and conditional writes, durable
  outbox and inbox processing, and S3 Vectors and pgvector adapters.
- Add efficient SQS polling and typed Lambda events, including API Gateway
  REST 1.0 and WebSocket. Invocation spans use `faas.invocation.id` and
  classify scheduled EventBridge events with `faas.trigger=timer`.
- Include document AI and RAG examples. The optional RAG integration test
  uses Ollama for embeddings and generation and checks the returned citation.

## Verification

- `make all`, catalog checks, list lint, sibling-version preflight, and release planning.
- Race tests for the release candidates and the Lambda and RAG harnesses.
- `make aws-emulator-test` passed with AWS Emulator 1.0.1046.
- External consumer compilation of all planned versions through a disposable
  file proxy, with no workspace or module replacements in the consumer.
- Ollama 0.13.5 and PostgreSQL 17 with pgvector passed the RAG integration
  three times. Every run returned 30 days and cited `returns`.
- AWS Emulator 1.0.1046 delivered REST and WebSocket events to a supported
  Python Lambda. The captured REST envelope and WebSocket lifecycle events
  passed through the Go router locally. The emulator rejected the
  `provided.al2023` runtime. Managed Bedrock operations use protocol fixtures.

## Release after merge

The catalog approves nine first releases at `v0.1.0` and fifteen updates at
`v0.2.0`. Existing tags remain immutable. Examples and harnesses are outside
the publication plan.

The dry run used the workflow's dependency levels and excluded existing tags.
Every selected sibling requirement resolves to a candidate in an earlier level
or to an existing release.

### Level 0

- `llm/v0.2.0`
- `vector/v0.1.0`

### Level 1

- `aws/bedrock/v0.2.0`
- `aws/bedrockagent/v0.1.0`
- `aws/comprehend/v0.2.0`
- `aws/dynamodbstreams/v0.2.0`
- `aws/guardrails/v0.1.0`
- `aws/kinesis/v0.2.0`
- `aws/knowledgebase/v0.1.0`
- `aws/queue/v0.2.0`
- `aws/rekognition/v0.2.0`
- `aws/s3vectors/v0.2.0`
- `aws/sagemaker/v0.2.0`
- `aws/storage/v0.2.0`
- `aws/table/v0.2.0`
- `aws/textract/v0.2.0`
- `aws/transcribe/v0.2.0`
- `llm/openai/v0.2.0`
- `llm/otel/v0.1.0`
- `vector/pgvector/v0.1.0`

### Level 2

- `aws/durable/v0.1.0`
- `aws/lambdaevents/v0.1.0`
- `llm/bedrock/v0.2.0`
- `vector/s3/v0.1.0`

Publishing requires a qualifying pull-request merge into `master` and
successful post-merge runs of CI Pipeline, Lint Code, Integration Tests and
Makefile CI. The workflow then pushes approved tags by dependency level and
creates a GitHub Release per tag.

## Suggested commits

- `✨ Add API Gateway REST and WebSocket Lambda adapters`
- `✅ Qualify RAG with Ollama and pgvector`
- `🔖 Prepare AWS AI and Lambda module releases`
