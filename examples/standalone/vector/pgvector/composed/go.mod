module example.com/vector-pgvector-composed

go 1.27.0

require github.com/skolldire/go-engine/vector/pgvector v0.1.0

require github.com/skolldire/go-engine/vector v0.1.0 // indirect

replace github.com/skolldire/go-engine/vector/pgvector => ../../../../../vector/pgvector

replace github.com/skolldire/go-engine/vector => ../../../../../vector
