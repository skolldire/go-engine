module example.com/provider-redis-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/redis => ../../../../../../engine/providers/redis

replace github.com/skolldire/go-engine/database/redis/native => ../../../../../../database/redis/native

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

require (
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/database/redis/native v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
	github.com/skolldire/go-engine/engine/providers/redis v0.0.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/redis/go-redis/v9 v9.23.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config
