module example.com/idempotency-sqlite-composed

go 1.27.4

require (
	github.com/skolldire/go-engine/database/sqlite v0.0.0
	github.com/skolldire/go-engine/idempotency v0.0.0
	github.com/skolldire/go-engine/idempotency/sqlite v0.0.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/skolldire/go-engine/database/atomic v0.0.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.63.0 // indirect
)

replace github.com/skolldire/go-engine/idempotency/sqlite => ../../../../../idempotency/sqlite

replace github.com/skolldire/go-engine/idempotency => ../../../../../idempotency

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic

replace github.com/skolldire/go-engine/database/sqlite => ../../../../../database/sqlite
