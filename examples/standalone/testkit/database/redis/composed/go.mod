module example.com/redis-testkit-composed

go 1.27.0

require github.com/skolldire/go-engine/testkit/database/redis v0.1.0

require (
	github.com/alicebob/miniredis/v2 v2.40.0 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
)

replace github.com/skolldire/go-engine/testkit/database/redis => ../../../../../../testkit/database/redis
