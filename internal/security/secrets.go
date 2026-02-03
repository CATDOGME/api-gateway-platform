package security

import (
	"fmt"
	"os"
	"strings"
)

// LoadSecret 支持两种形式：
// 1) "env:VAR_NAME"
// 2) "file:/path/to/secret"
// 3) 直接值：原样返回（便于本地开发）
func LoadSecret(ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", nil
	}
	if strings.HasPrefix(ref, "env:") {
		key := strings.TrimSpace(strings.TrimPrefix(ref, "env:"))
		v, ok := os.LookupEnv(key)
		if !ok {
			return "", fmt.Errorf("secret env %q not set", key)
		}
		return v, nil
	}
	if strings.HasPrefix(ref, "file:") {
		path := strings.TrimSpace(strings.TrimPrefix(ref, "file:"))
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read secret file %q: %w", path, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return ref, nil
}
