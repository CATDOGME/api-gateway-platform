package policy

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Version：策略版本号（用于热更新）
//
// v0 建议：
// - Admin publish 时生成（time_ms / db_auto_inc / snowflake）
// - Gateway 订阅版本变更，拉取快照并 atomic swap
type Version struct {
	Value int64 `json:"value"`
}

func NewVersion(v int64) Version { return Version{Value: v} }

func (v Version) String() string { return strconv.FormatInt(v.Value, 10) }

func (v Version) IsZero() bool { return v.Value == 0 }

func (v Version) After(o Version) bool { return v.Value > o.Value }

func (v Version) Equal(o Version) bool { return v.Value == o.Value }

func ParseVersion(s string) (Version, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return Version{}, fmt.Errorf("parse version: %w", err)
	}
	return Version{Value: n}, nil
}

// NowVersionMS：用 time_ms 生成版本（仅工具函数；真正生成建议在 publish 端统一）
func NowVersionMS() Version {
	return Version{Value: time.Now().UnixMilli()}
}
