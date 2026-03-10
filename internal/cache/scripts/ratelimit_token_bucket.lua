

-- Token Bucket Limiter (Redis Lua)
-- KEYS[1] = state key
-- ARGV[1] = now_ms
-- ARGV[2] = qps (tokens per second)
-- ARGV[3] = burst (bucket capacity)
-- ARGV[4] = ttl_ms (state ttl)

local key = KEYS[1]
local now_ms = tonumber(ARGV[1])
local qps = tonumber(ARGV[2])
local burst = tonumber(ARGV[3])
local ttl_ms = tonumber(ARGV[4])

-- state fields
-- tokens: current tokens (float)
-- ts: last refill timestamp in ms
local tokens = redis.call("HGET", key, "tokens")
local ts = redis.call("HGET", key, "ts")

if tokens == false or ts == false then
  tokens = burst
  ts = now_ms
else
  tokens = tonumber(tokens)
  ts = tonumber(ts)
end

-- refill
local delta_ms = now_ms - ts
if delta_ms < 0 then
  delta_ms = 0
end
local refill = (delta_ms / 1000.0) * qps
tokens = math.min(burst, tokens + refill)
ts = now_ms

local allowed = 0
local remaining = 0
local retry_after = 0

if tokens >= 1.0 then
  allowed = 1
  tokens = tokens - 1.0
  remaining = math.floor(tokens)
else
  allowed = 0
  remaining = 0
  local need = 1.0 - tokens
  retry_after = math.ceil((need / qps) * 1000.0)
end

redis.call("HSET", key, "tokens", tokens, "ts", ts)
redis.call("PEXPIRE", key, ttl_ms)

return { allowed, remaining, retry_after }
