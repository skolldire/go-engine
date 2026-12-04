# AWS AI platform qualification

## Baseline

The working branch was compared with the local published `<module>/v0.1.0`
tags. The paths for LLM, Bedrock, Textract, storage, DynamoDB, S3 Vectors,
Comprehend, Rekognition, Transcribe and SageMaker had no committed differences
from those tags at the start of the work. The queue had ten changed paths
covering batch polling, visibility, acknowledgements and event envelopes.

| Capability | Baseline | Evidence at the tag or branch |
| --- | --- | --- |
| Structured output | Partial | [ConverseJSON](../llm/llm.go) decoded and validated values. It returned neither generation options nor model metadata. |
| Multi-turn and streaming | Partial | [ChatProvider](../llm/chat.go) exposed text and text fragments. [Bedrock](../llm/bedrock/chat.go) and [OpenAI](../llm/openai/chat.go) already reported text-chat usage. |
| Structured tools and multimodal input | Absent | The text message contained a role and one string. Bedrock used a private tool only to format structured output. |
| Embedding batches | Present | [Bedrock](../llm/bedrock/embed.go) invokes Titan once per input. [OpenAI](../llm/openai/embed.go) reorders results using returned indices and validates dimensions. Both report usage when available. |
| Fake and telemetry | Partial | [llmtest](../llm/llmtest/provider.go) recorded text, structured and embedding requests. There was no GenAI decorator. |
| Expense extraction | Partial | [AnalyzeExpense](../aws/textract/textract.go) was synchronous. The invoice included vendor, date, total and items. |
| Verified object reads | Partial | [ConfirmUpload](../aws/storage/upload.go) reported the version and ETag. [Open](../aws/storage/open.go) supported byte ranges. |
| Query pages and conditional writes | Partial | [DynamoDB client](../aws/table/table.go) had automatic pagination and atomic unconditional puts and deletes. |
| Queue recovery | Partial | [Queue polling](../aws/queue/consume.go) extended visibility and supported delayed redelivery. ACK retry behavior was internal. |
| DynamoDB outbox and inbox | Absent | [Outbox](../outbox/outbox.go) exposed the broker and SQL-backed durability contracts. |
| Guardrails, Knowledge Bases and Agents Classic | Absent | The [Bedrock runtime client](../aws/bedrock/bedrock.go) exposed generation and embeddings. |
| Vector stores | Partial | [S3 Vectors](../aws/s3vectors/s3vectors.go) supported put, metadata lookup and filtered query. No common vector port or pgvector adapter existed. |
| AWS AI service operations | Partial | Existing operations were [sentiment](../aws/comprehend/comprehend.go), [labels](../aws/rekognition/rekognition.go), [transcription start/status](../aws/transcribe/transcribe.go) and [prediction](../aws/sagemaker/sagemaker.go). |

## Implemented changes and evidence

| Area | Public entry points and examples | Qualification and limits |
| --- | --- | --- |
| Structured LLM | [ConverseJSONWithUsage](../llm/structured.go), [document example](../examples/document-ai) | Local JSON Schema validation uses no network. Compatible endpoints exercise the protocol in local fixtures. Unsupported option classification depends on the provider returning a recognizable validation error. |
| Tools and multimodal | [TurnProvider](../llm/turn.go), [Bedrock adapter](../llm/bedrock/turn.go), [OpenAI adapter](../llm/openai/turn.go), [recording fake](../llm/llmtest/turn.go) | Tools are returned for application authorization and execution. Streaming fixtures verify delivery before completion, fragmented arguments and early consumer exit. Model-specific multimodal support and inference quality require provider verification. |
| Embedding batches and telemetry | [Embedder](../llm/embed.go), [telemetry decorator](../llm/otel), [RAG example](../examples/rag) | Existing adapter fixtures exercise batch ordering and token counts. A local pgvector instance exercises indexing, filtering and source retrieval with fixture model outputs. Provider-side partial failure rejects the logical batch. |
| Textract | [StartExpenseAnalysis, GetExpenseAnalysis, WaitExpenseAnalysis](../aws/textract/async.go) | CBOR fixture exercises bounded polling and a two-page response. It does not establish OCR quality or AWS service availability. |
| S3, DynamoDB, SQS | [OpenWithOptions](../aws/storage/open.go), [QueryPage](../aws/table/page.go), [TransactionConditional](../aws/table/conditional.go), [ConsumeOptions](../aws/queue/consume.go) | A local S3 protocol fixture checks version pinning and preconditions. DynamoDB GSI pagination, incompatible cursors and transaction conflicts are qualified by AWS Emulator. The queue uses separate acknowledgement and processing budgets. |
| Durable state and redelivery | [DynamoDB durable adapter](../aws/durable), [document example](../examples/document-ai) | A store fixture verifies relay recovery after publish succeeds and acknowledgement fails. The document example verifies upload, persistence and redelivery in AWS Emulator with extraction and generation fixtures. Relay scheduling and aggregate discovery belong to the application. |
| Managed Bedrock | [Guardrails](../aws/guardrails), [Knowledge Bases](../aws/knowledgebase), [Agents Classic](../aws/bedrockagent) | Modelled service response fixtures exercise policy decisions, retrieval filters and agent return-control. These operations are not qualified against a real AWS account. The knowledge-base adapter targets vector-backed knowledge bases. Agents Classic requires an existing deployment. |
| Vector port | [Store](../vector), [pgvector](../vector/pgvector), [S3 adapter](../vector/s3) | Lower cosine distance means nearer. The RAG example verifies the PostgreSQL path locally. The S3 adapter requires a provisioned cosine index. |
| Other AWS AI adapters | [DetectPII](../aws/comprehend/pii.go), [DetectModerationLabels](../aws/rekognition/moderation.go), [Wait and Result](../aws/transcribe/result.go), [InvokeJSONWithOptions](../aws/sagemaker/sagemaker.go) | Administrative provisioning, training, batch jobs beyond Transcribe, custom moderation adapters and service-wide operation parity remain outside the runtime adapters. |

AWS Emulator 1.0.961 on Linux ARM64 passed the verified-upload overwrite
check, DynamoDB indexed pagination and conditional writes, SQS redelivery in
the document pipeline, and source retrieval through S3 Vectors in the RAG
example. The RAG example also retrieved the expected source with PostgreSQL
17 and pgvector. The examples used extraction and generation fixtures. No
AWS account or real model was used to qualify new inference capabilities.

## Publishing constraints

Existing entry points remain available. Publish the modules with additive changes
before releasing new adapters that call their new methods. Local replacements
keep the development tree buildable while the published tags still contain the
original contracts.

## Service references

- [Bedrock Converse](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html)
- [StartExpenseAnalysis](https://docs.aws.amazon.com/textract/latest/APIReference/API_StartExpenseAnalysis.html)
- [GetExpenseAnalysis](https://docs.aws.amazon.com/textract/latest/APIReference/API_GetExpenseAnalysis.html)
- [S3 GetObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html)
- [DynamoDB TransactWriteItems](https://docs.aws.amazon.com/amazondynamodb/latest/APIReference/API_TransactWriteItems.html)
- [ApplyGuardrail](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_ApplyGuardrail.html)
- [Knowledge Base Retrieve](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_agent-runtime_Retrieve.html)
- [InvokeAgent](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_agent-runtime_InvokeAgent.html)
