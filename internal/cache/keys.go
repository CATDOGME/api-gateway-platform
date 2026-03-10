package cache

import "fmt"

// Keys：统一管理所有 Redis key 前缀。
// 不要在业务代码里拼字符串；统一从这里出，便于变更与审计。
type Keys struct {
	Prefix string // 全局前缀，例如 "gw:"（可为空）

	APIKeyPrefix    string // apikey meta cache： "apikey:"
	ACLPrefix       string // acl cache： "acl:"
	PolicyPrefix    string // policy snapshot： "policy:snapshot:"
	RateLimitPrefix string // rate limit state： "rate:"
	QuotaPrefix     string // quota state： "quota:"
}

func DefaultKeys() Keys {
	return Keys{
		Prefix:          "",
		APIKeyPrefix:    "apikey:",
		ACLPrefix:       "acl:",
		PolicyPrefix:    "policy:snapshot:",
		RateLimitPrefix: "rate:",
		QuotaPrefix:     "quota:",
	}
}

func (k Keys) withPrefix(s string) string {
	if k.Prefix == "" {
		return s
	}
	return k.Prefix + s
}

// APIKeyMetaKey：缓存 apikey 元信息（按 hash）
// 例：apikey:hash:<sha256>
func (k Keys) APIKeyMetaKey(keyHash string) string {
	return k.withPrefix(fmt.Sprintf("%shash:%s", k.APIKeyPrefix, keyHash))
}

// APIKeyMetaIDKey：缓存 apikey 元信息（按 id）
// 例：apikey:id:<keyID>
func (k Keys) APIKeyMetaIDKey(keyID int64) string {
	return k.withPrefix(fmt.Sprintf("%sid:%d", k.APIKeyPrefix, keyID))
}

// ACLTenantKey：tenant 级 ACL cache
// 例：acl:tenant:<tenantID>
func (k Keys) ACLTenantKey(tenantID int64) string {
	return k.withPrefix(fmt.Sprintf("%stenant:%d", k.ACLPrefix, tenantID))
}

// ACLKeyKey：key 级 ACL cache
// 例：acl:key:<keyID>
func (k Keys) ACLKeyKey(keyID int64) string {
	return k.withPrefix(fmt.Sprintf("%skey:%d", k.ACLPrefix, keyID))
}

// PolicySnapshotKey：策略快照（版本化）
// 例：policy:snapshot:<tenantID>:<version>
func (k Keys) PolicySnapshotKey(tenantID int64, version int64) string {
	return k.withPrefix(fmt.Sprintf("%s%d:%d", k.PolicyPrefix, tenantID, version))
}

// RateLimitStateKey：限流状态（token bucket）
// 例：rate:<tenantID>:<routeID>:<keyID>
func (k Keys) RateLimitStateKey(tenantID, routeID, keyID int64) string {
	return k.withPrefix(fmt.Sprintf("%s%d:%d:%d", k.RateLimitPrefix, tenantID, routeID, keyID))
}

// QuotaStateKey：配额状态（窗口计数）
// 例：quota:<tenantID>:<routeID>:<keyID>:<window>
func (k Keys) QuotaStateKey(tenantID, routeID, keyID int64, window string) string {
	return k.withPrefix(fmt.Sprintf("%s%d:%d:%d:%s", k.QuotaPrefix, tenantID, routeID, keyID, window))
}
