package openapi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// DiffMarkdown v0：输出 hash 对比结果（占位）。
// 后续你可以接入真实的 OpenAPI diff（breaking changes 检查等）。
func DiffMarkdown(oldRaw, newRaw []byte) string {
	oh := sha256.Sum256(oldRaw)
	nh := sha256.Sum256(newRaw)
	return fmt.Sprintf(
		"# OpenAPI Diff (v0)\n\n- old: `%s`\n- new: `%s`\n\n> v0 仅做 hash 对比；后续接入结构化 diff。\n",
		hex.EncodeToString(oh[:]),
		hex.EncodeToString(nh[:]),
	)
}
