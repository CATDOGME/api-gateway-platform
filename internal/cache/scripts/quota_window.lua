-- Window Quota Counter (Redis Lua)
-- KEYS[1] = quota key
-- ARGV[1] = now_ms
-- ARGV[2] = window ("daily" | "hourly")
-- ARGV[3] = limit
-- ARGV[4] = count (consume)
-- ARGV[5] = ttl_ms (fallback safety ttl)

local key = KEYS[1]
local now_ms = tonumber(ARGV[1])
local window = tostring(ARGV[2])
local limit = tonumber(ARGV[3])
local cost = tonumber(ARGV[4])
local ttl_ms = tonumber(ARGV[5])

if now_ms == nil or limit == nil or cost == nil or ttl_ms == nil then
  return redis.error_reply("invalid arguments")
end
if limit <= 0 or cost <= 0 or ttl_ms <= 0 then
  return redis.error_reply("invalid numeric arguments")
end

local function floor(n)
  return math.floor(n)
end

local function compute_reset_after_ms(now_ms, window_name, fallback_ttl_ms)
  local now_sec = floor(now_ms / 1000)
  local sec_in_day = 86400

  if window_name == "hourly" then
    local next_hour_sec = (floor(now_sec / 3600) + 1) * 3600
    local remain_sec = next_hour_sec - now_sec
    if remain_sec <= 0 then
      remain_sec = 1
    end
    return remain_sec * 1000
  end

  if window_name == "daily" then
    local next_day_sec = (floor(now_sec / sec_in_day) + 1) * sec_in_day
    local remain_sec = next_day_sec - now_sec
    if remain_sec <= 0 then
      remain_sec = 1
    end
    return remain_sec * 1000
  end

  -- 未识别窗口时回退到上层传入的 ttl
  return fallback_ttl_ms
end

local reset_after = compute_reset_after_ms(now_ms, window, ttl_ms)
local px = reset_after
if px <= 0 then
  px = ttl_ms
end

local current = redis.call("GET", key)
if current == false then
  current = 0
else
  current = tonumber(current)
  if current == nil then
    current = 0
  end
end

local allowed = 0
local remaining = 0

if (current + cost) <= limit then
  allowed = 1
  current = current + cost
  remaining = limit - current
else
  allowed = 0
  remaining = 0
end

redis.call("SET", key, current, "PX", px)

return { allowed, remaining, reset_after }