package openapi

import (
	"fmt"
	"os"
)

// Spec 表示加载后的 OpenAPI 文档（v0 先当原始文本）
type Spec struct {
	Path string
	Raw  []byte
}

func LoadSpec(path string) (*Spec, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read openapi spec: %w", err)
	}
	return &Spec{Path: path, Raw: b}, nil
}

// GeneratePlaceholder 用于“先把系统跑起来”的阶段：
// 后续你会用真实路由/DTO 生成 OpenAPI，这里先留入口。
func GeneratePlaceholder() []byte {
	return []byte("openapi: 3.0.0\ninfo:\n  title: api-gateway-platform\n  version: 0.0.0\npaths: {}\n")
}
