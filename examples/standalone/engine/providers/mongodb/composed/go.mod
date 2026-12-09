module example.com/provider-mongodb-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/mongodb => ../../../../../../engine/providers/mongodb

replace github.com/skolldire/go-engine/database/mongodb/native => ../../../../../../database/mongodb/native

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/database/mongodb/native v0.1.2
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/mongodb v0.1.2
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/montanaflynn/stats v0.15.0 // indirect
	github.com/xdg-go/scram v1.4.0 // indirect
	github.com/xdg-go/stringprep v1.0.5 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	go.mongodb.org/mongo-driver v1.17.10 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/config => ../../../../../../config
