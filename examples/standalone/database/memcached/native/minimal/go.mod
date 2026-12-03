module example.com/l14-memcached-minimal

go 1.27.0

require github.com/skolldire/go-engine/database/memcached/native v0.0.0

require github.com/bradfitz/gomemcache v0.0.0-20260422231931-4d751bb6e37c // indirect

replace github.com/skolldire/go-engine/database/memcached/native => ../../../../../../database/memcached/native
