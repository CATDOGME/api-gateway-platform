-- Window Quota Counter (Redis Lua)
-- KEYS[1] = quota key
-- ARGV[1] = now_ms
-- ARGV[2] = window ("daily" | "hourly")
-- ARGV[3] = limit
-- ARGV[4] = count (consume)
-- ARGV[5] = ttl_ms (state ttl, safety)

local key = KEYS[1]
local now_ms = tonumber(ARGV[1])
local window = tostring(ARGV[2])
local limit = tonumber(ARGV[3])
local cost = tonumber(ARGV[4])
local ttl_ms = tonumber(ARGV[5])

local current = redis.call("GET", key)
if current == false then
  current = 0
else
  current = tonumber(current)
end

local allowed = 0
local remaining = 0
local reset_after = 0

if (current + cost) <= limit then
  allowed = 1
  current = current + cost
  remaining = limit - current
else
  allowed = 0
  remaining = 0
end

-- 简化版 reset_after：由上层决定窗口 reset 逻辑；这里先用 ttl_ms 作为近似。
-- 后期你可以把“窗口对齐到自然日/整点”的精确重置时间放到 Lua 里算。
reset_after = ttl_ms

redis.call("SET", key, current, "PX", ttl_ms)

return { allowed, remaining, reset_after }
