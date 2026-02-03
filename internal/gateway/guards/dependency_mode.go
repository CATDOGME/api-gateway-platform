package guards

import "strings"

// DependencyMode：依赖故障策略
// - FailClose：依赖异常时拒绝请求（更安全）
// - FailOpen：依赖异常时放行请求（更可用）
type DependencyMode int

const (
	FailClose DependencyMode = iota
	FailOpen
)

func (m DependencyMode) String() string {
	switch m {
	case FailOpen:
		return "fail_open"
	default:
		return "fail_close"
	}
}

func ParseDependencyMode(s string) DependencyMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "fail_open", "open":
		return FailOpen
	default:
		return FailClose
	}
}

// Decide：依赖异常时，是否允许继续走主链路。
func (m DependencyMode) DecideOnError() bool {
	return m == FailOpen
}
