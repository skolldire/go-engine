# Vector store port

Compose an embedding generator with a Store. Put and Delete use stable keys. Query returns ascending cosine distance with exact string metadata filters. The limit defaults to 10 and is bounded at 100.
