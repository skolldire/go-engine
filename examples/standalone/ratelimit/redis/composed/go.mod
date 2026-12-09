module example.com/redis-rate-limit-composed

go 1.27.0

require (
	github.com/redis/go-redis/v9 v9.24.1
	github.com/skolldire/go-engine/ratelimit/redis v0.1.2
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/skolldire/go-engine/ratelimit/redis => ../../../../../ratelimit/redis
