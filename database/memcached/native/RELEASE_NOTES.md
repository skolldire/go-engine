# v0.1.0

The Memcached adapter exposes configurable construction, a health probe, and a native SDK escape hatch. Connections created by the adapter have explicit ownership. Legacy command wrappers and process-wide logging toggles are replaced by native SDK commands and application composition.

The approved publication path is `github.com/skolldire/go-engine/database/memcached/native`, with first tag `database/memcached/native/v0.1.0`.

The module passed independent Darwin ARM64 Go 1.27.4 race tests, including the
standard goroutine leak profile, and passed vet and repository lint. Its
configuration fuzzer passed a 15-second run. The minimal and composed consumer
programs ran from their own modules. Live service qualification can be run
using the environment variable in the README.
