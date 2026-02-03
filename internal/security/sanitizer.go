package security

import (
	"strings"
)

// MaskKeepLast 用 maskChar 覆盖字符串前部，仅保留末尾 keepLast。
// keepLast<=0 => 全遮罩
func MaskKeepLast(s string, keepLast int, maskChar string) string {
	if s == "" {
		return s
	}
	if maskChar == "" {
		maskChar = "*"
	}
	r := []rune(s)
	if keepLast < 0 {
		keepLast = 0
	}
	if keepLast >= len(r) {
		return s
	}
	maskLen := len(r) - keepLast
	return strings.Repeat(maskChar, maskLen) + string(r[maskLen:])
}

// SanitizeHeaderValue 针对 header 值做脱敏：apikey/bearer/token 等。
func SanitizeHeaderValue(key, val string, keepLast int, maskChar string) string {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "authorization" {
		// "Bearer xxxx" / "Basic xxxx"：只遮罩凭据部分
		parts := strings.SplitN(val, " ", 2)
		if len(parts) == 2 {
			return parts[0] + " " + MaskKeepLast(parts[1], keepLast, maskChar)
		}
		return MaskKeepLast(val, keepLast, maskChar)
	}
	if strings.Contains(k, "api-key") || strings.Contains(k, "apikey") || strings.Contains(k, "token") {
		return MaskKeepLast(val, keepLast, maskChar)
	}
	return val
}
