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
a generation model in `model`, `embedding_model: amazon.titan-embed-text-v2:0`
and a supported Titan dimension, or choose `backend: openai` with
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

## Scope and migration

The demo writes new keys scoped by tenant, collection and embedding
generation. Existing unscoped entries are ignored. The demo uses a fixed
tenant and trusted policy collection. Replace both with authenticated
scope in a service. Equality filters apply before ranking. The callback
checks individual sources again before building context and accepting a
citation. A missing or revoked top hit produces an abstention. For complex
ACLs use an authorized index partition or a database query enforcing
permissions before ranking. A citation check does not prove factual support.

For a model revision or preprocessing change, use a separate index and
generation even with matching dimensions. Backfill authorized sources,
propagate removals, compare coverage and recall, then switch encoder and
index together. Retain a synchronized previous index for rollback.

Set `generation` in app.yaml to an immutable revision of the corpus and
preprocessing configuration. The example includes this value, backend,
embedding model and dimension in the metadata filter. Change the generation
when a model alias is repointed. Invalid or revoked citations yield an
abstention. The application must still determine semantic relevance.

The example now calls vector.WithNamespace for all writes and queries.
Rebuild any existing demo corpus with the new namespace. Old unscoped
keys remain untouched and cannot satisfy the new filter. Reserve the
go_engine_namespace metadata field as filterable in S3 Vectors.
