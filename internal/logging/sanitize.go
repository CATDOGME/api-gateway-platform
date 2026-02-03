package logging

import "strings"

// MaskSecret：脱敏（apikey/token）
// keepLast：保留末尾 N 位；其余用 maskChar 填充
func MaskSecret(s, maskChar string, keepLast int) string {
	if s == "" {
		return ""
	}
	if maskChar == "" {
		maskChar = "*"
	}
	if keepLast < 0 {
		keepLast = 0
	}
	if keepLast == 0 {
		return strings.Repeat(maskChar, min(len(s), 32))
	}
	if len(s) <= keepLast {
		return strings.Repeat(maskChar, min(len(s), 32))
	}
	maskedLen := len(s) - keepLast
	if maskedLen > 64 { // 避免日志超长
		maskedLen = 64
	}
	return strings.Repeat(maskChar, maskedLen) + s[len(s)-keepLast:]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
