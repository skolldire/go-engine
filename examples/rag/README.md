# Retrieval with a replaceable vector store

Provision PostgreSQL with pgvector and run:

```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE TABLE embeddings (id text PRIMARY KEY, embedding vector(2) NOT NULL, metadata jsonb NOT NULL);
```

Set `RAG_POSTGRES_DSN` and run `GOWORK=off go run .`. With the fixture
backend, the two known embeddings and answer are deterministic. The
example still writes, filters and ranks vectors through the configured store
and validates the answer against retrieved source IDs.

For S3 Vectors, set `store: s3` and supply a cosine index and matching
dimension. For live inference, set `backend: bedrock` and select
a model and supported Titan dimension, or choose `backend: openai` with
the chat and embedding endpoints and models. The vector dimension must
match the embedding model and the provisioned index.
