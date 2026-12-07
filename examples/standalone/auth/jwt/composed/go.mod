module example.com/auth-jwt-composed

go 1.27.0

require (
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/skolldire/go-engine/auth/jwt v0.1.0
	github.com/skolldire/go-engine/health v0.1.0
)

replace github.com/skolldire/go-engine/auth/jwt => ../../../../../auth/jwt

replace github.com/skolldire/go-engine/health => ../../../../../health
