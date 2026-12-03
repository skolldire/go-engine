module github.com/skolldire/go-engine/engine/providers/memcached

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/database/memcached/native v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
)

require (
	github.com/bradfitz/gomemcache v0.0.0-20260422231931-4d751bb6e37c // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
)

replace github.com/skolldire/go-engine/database/memcached/native => ../../../database/memcached/native

replace github.com/skolldire/go-engine/engine => ../../../engine

replace github.com/skolldire/go-engine/config => ../../../config
