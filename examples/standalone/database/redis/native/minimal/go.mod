module example.com/l14-redis-minimal

go 1.27.0

require github.com/skolldire/go-engine/database/redis/native v0.1.1

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/skolldire/go-engine/database/redis/native => ../../../../../../database/redis/native
