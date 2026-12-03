# testkit/database/redis

Call Open with DefaultConfig and register Close with your test cleanup.
Point your normal Redis client at Addr, seed values with Set and advance
expiration with FastForward. The fixture implements the supported Miniredis
commands in-process. Use a real Redis server for unsupported commands and
cluster, network or TLS behavior.
