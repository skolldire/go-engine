module example.com/l14-memcached-composed

go 1.27.0

replace github.com/skolldire/go-engine/database/memcached/native => ../../../../../../database/memcached/native

require (
	github.com/skolldire/go-engine/database/memcached/native v0.0.0
	github.com/skolldire/go-engine/health v0.0.0
)

require github.com/bradfitz/gomemcache v0.0.0-20260422231931-4d751bb6e37c // indirect

replace github.com/skolldire/go-engine/health => ../../../../../../health
