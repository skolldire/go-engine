# postgres composed

GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly go test ./...

Local replaces point only at selected repository modules. No engine/legacy dependencies. Server adapters demonstrate pure construction; real server transaction acceptance is executed in harness/sql-integration with explicit ephemeral service addresses. SQLite examples use a real in-memory engine. No service is replaced with a fake.
