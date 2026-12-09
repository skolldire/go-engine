module github.com/skolldire/go-engine/engine/providers/sqlite

go 1.27.0

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/database/atomic v0.1.0
	github.com/skolldire/go-engine/database/sqlite v0.1.3
	github.com/skolldire/go-engine/engine v0.1.0
)

require (
	github.com/chzyer/readline v1.5.1 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/pprof v0.0.0-20261207092506-5fc685c84086 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/ianlancetaylor/demangle v0.0.0-20250417193237-f615e6bd150b // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.2.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261202151440-a64a06f94404 // indirect
	golang.org/x/tools v0.53.0 // indirect
	modernc.org/gc/v3 v3.2.1 // indirect
	modernc.org/libc v1.83.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	modernc.org/strutil v1.2.1 // indirect
	modernc.org/token v1.1.0 // indirect
)

replace github.com/skolldire/go-engine/database/sqlite => ../../../database/sqlite

replace github.com/skolldire/go-engine/engine => ../../../engine

replace github.com/skolldire/go-engine/config => ../../../config

replace github.com/skolldire/go-engine/database/atomic => ../../../database/atomic
