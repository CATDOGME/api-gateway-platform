package policy

import (
	"hash/fnv"
	"strings"
)

// DecideFlag：根据 FeatureFlag 判断是否启用
//
// 约定：
// - mode=hash_by_key：对 apiKey 做 hash 分桶，percent 控制命中比例
// - mode=header：headerKey/headerValue 命中则启用
// - mode=tenant：按 tenantID 做 hash 分桶（不依赖 key）
func DecideFlag(flag FeatureFlag, tenantID int64, apiKey string, headers map[string]string) bool {
	if !flag.Enabled {
		return false
	}

	switch strings.ToLower(flag.Mode) {
	case "header":
		if flag.HeaderKey == "" {
			return false
		}
		v := headers[strings.TrimSpace(flag.HeaderKey)]
		if flag.HeaderValue == "" {
			// 只要带 header 即启用
			return v != ""
		}
		return v == flag.HeaderValue

	case "tenant":
		p := clampPercent(flag.Percent)
		if p <= 0 {
			return false
		}
		if p >= 100 {
			return true
		}
		b := BucketInt64(tenantID, 100)
		return b < p

	default: // hash_by_key
		p := clampPercent(flag.Percent)
		if p <= 0 {
			return false
		}
		if p >= 100 {
			return true
		}
		b := BucketString(apiKey, 100)
		return b < p
	}
}

// BucketString：hash 分桶（0..buckets-1）
func BucketString(s string, buckets int) int {
	if buckets <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return int(h.Sum32() % uint32(buckets))
}

func BucketInt64(v int64, buckets int) int {
	if buckets <= 0 {
		return 0
	}
	// 简单混合：避免低位聚集
	x := uint64(v)
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	return int(x % uint64(buckets))
}

func clampPercent(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}
