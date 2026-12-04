module example.com/circuitbreaker-composed

go 1.27.0

require github.com/skolldire/go-engine/circuitbreaker v0.1.0

replace github.com/skolldire/go-engine/circuitbreaker => ../../../../circuitbreaker

require github.com/skolldire/go-engine/client v0.1.0

replace github.com/skolldire/go-engine/client => ../../../../client

require github.com/skolldire/go-engine/retry v0.1.0

replace github.com/skolldire/go-engine/retry => ../../../../retry
