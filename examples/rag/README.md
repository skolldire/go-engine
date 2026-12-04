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

## Verify with Ollama and pgvector

Run Ollama locally (verified with 0.13.5), then download the two models.

```sh
ollama pull all-minilm
ollama pull qwen2.5:0.5b
docker run --rm -d --name rag-postgres -p 127.0.0.1:55432:5432 \
  -e POSTGRES_PASSWORD=rag-local pgvector/pgvector:pg17
```

Once `docker exec rag-postgres pg_isready -U postgres` reports that the server
accepts connections, provision the dedicated test table. This example writes
the fixed keys `returns` and `shipping`.

```sh
docker exec -i rag-postgres psql -U postgres -v ON_ERROR_STOP=1 <<'SQL'
CREATE EXTENSION vector;
CREATE TABLE embeddings (id text PRIMARY KEY, embedding vector(384) NOT NULL, metadata jsonb NOT NULL);
SQL

cd examples/rag
GO_ENGINE_TEST_OLLAMA_URL=http://127.0.0.1:11434 \
RAG_POSTGRES_DSN='postgres://postgres:rag-local@127.0.0.1:55432/postgres?sslmode=disable' \
GOWORK=off go test -race -count=1 -run '^TestOllamaPGVectorRAG$' -v
docker stop rag-postgres
```

The test calls Ollama for all three embeddings and for the JSON answer.
It passes when the answer contains `30 days` and cites `returns`.
To run the CLI instead, keep the database running and set `backend: openai`,
`dimension: 384`, `model: qwen2.5:0.5b`, and
`embedding_model: all-minilm` in your YAML. Set `endpoint` and
`embedding_endpoint` to the Ollama base URL followed by
`/v1/chat/completions` and `/v1/embeddings` respectively. Run
`GOWORK=off go run .` with the same DSN and an empty `OPENAI_API_KEY`.
