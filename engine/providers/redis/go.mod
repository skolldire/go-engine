module github.com/skolldire/go-engine/engine/providers/redis

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/database/redis/native v0.1.2
	github.com/skolldire/go-engine/engine v0.1.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/skolldire/go-engine/database/redis/native => ../../../database/redis/native

replace github.com/skolldire/go-engine/engine => ../../../engine

replace github.com/skolldire/go-engine/config => ../../../config
