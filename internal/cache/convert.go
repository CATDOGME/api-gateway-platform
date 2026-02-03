package cache

import "fmt"

// toInt64 将 Redis Lua 返回的 any 转成 int64。
// go-redis 对 Lua 返回值可能是 int64 / float64 / string 等。
func toInt64(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case uint64:
		return int64(t)
	case float64:
		return int64(t)
	case string:
		var x int64
		_, _ = fmt.Sscan(t, &x)
		return x
	default:
		return 0
	}
}
