local capacity = tonumber(ARGV[1])
local cost = tonumber(ARGV[2])
local clock = redis.call("TIME")
local now = tonumber(clock[1]) * 1000000 + tonumber(clock[2])

-- Store the time when the bucket will be full again, in microseconds.
local full_at = now
local stored = redis.call("GET", KEYS[1])
if stored then
    full_at = math.max(now, tonumber(stored))
end

local available = capacity - (full_at - now)
if cost > available then
    return cost - available
end

full_at = full_at + cost
local ttl_ms = math.ceil((full_at - now) / 1000)
redis.call("SET", KEYS[1], string.format("%.0f", full_at), "PX", ttl_ms)
return 0
