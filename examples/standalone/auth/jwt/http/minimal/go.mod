module example.com/auth-jwt-http-minimal

go 1.27.0

require (
	github.com/skolldire/go-engine/auth/jwt v0.1.0
	github.com/skolldire/go-engine/auth/jwt/http v0.1.0
)

require github.com/golang-jwt/jwt/v5 v5.4.0 // indirect

replace github.com/skolldire/go-engine/auth/jwt/http => ../../../../../../auth/jwt/http

replace github.com/skolldire/go-engine/auth/jwt => ../../../../../../auth/jwt
