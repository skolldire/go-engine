module example.com/auth-jwt-http-composed

go 1.27.0

require (
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/skolldire/go-engine/auth/jwt v0.1.1
	github.com/skolldire/go-engine/auth/jwt/http v0.1.1
	github.com/skolldire/go-engine/health v0.1.0
	github.com/skolldire/go-engine/router v0.1.0
	github.com/skolldire/go-engine/router/errors v0.1.0
)

replace github.com/skolldire/go-engine/auth/jwt/http => ../../../../../../auth/jwt/http

replace github.com/skolldire/go-engine/auth/jwt => ../../../../../../auth/jwt

replace github.com/skolldire/go-engine/router => ../../../../../../router

replace github.com/skolldire/go-engine/router/errors => ../../../../../../router/errors

replace github.com/skolldire/go-engine/health => ../../../../../../health
