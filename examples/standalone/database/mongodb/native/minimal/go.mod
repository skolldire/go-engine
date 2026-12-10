module example.com/l14-mongodb-minimal

go 1.27.0

require github.com/skolldire/go-engine/database/mongodb/native v0.1.2

require (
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

replace github.com/skolldire/go-engine/database/mongodb/native => ../../../../../../database/mongodb/native
