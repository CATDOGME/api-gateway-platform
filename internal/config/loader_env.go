package config

import (
	"os"
	"strconv"
)

// 环境变量覆盖（可选）：只做少量关键字段演示。
// 后续你要做“所有字段可覆盖”再扩展即可（新增实现不改签名）。

func ApplyGatewayEnvOverrides(c *GatewayConfig) {
	if c == nil {
		return
	}
	if v := os.Getenv("GATEWAY_ADDR"); v != "" {
		c.Server.Addr = v
	}
	if v := os.Getenv("GATEWAY_LOG_LEVEL"); v != "" {
		c.Logging.Level = v
	}
	if v := os.Getenv("GATEWAY_MYSQL_DSN"); v != "" {
		c.MySQL.DSN = v
	}
	if v := os.Getenv("GATEWAY_REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
	if v := os.Getenv("GATEWAY_OVERLOAD_MAX_INFLIGHT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.Gateway.Limits.Overload.MaxInFlight = n
		}
	}
}

func ApplyAdminEnvOverrides(c *AdminConfig) {
	if c == nil {
		return
	}
	if v := os.Getenv("ADMIN_ADDR"); v != "" {
		c.Server.Addr = v
	}
	if v := os.Getenv("ADMIN_LOG_LEVEL"); v != "" {
		c.Logging.Level = v
	}
	if v := os.Getenv("ADMIN_MYSQL_DSN"); v != "" {
		c.MySQL.DSN = v
	}
	if v := os.Getenv("ADMIN_REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
}

func ApplyWorkerEnvOverrides(c *WorkerConfig) {
	if c == nil {
		return
	}
	if v := os.Getenv("WORKER_LOG_LEVEL"); v != "" {
		c.Logging.Level = v
	}
	if v := os.Getenv("WORKER_MYSQL_DSN"); v != "" {
		c.MySQL.DSN = v
	}
	if v := os.Getenv("WORKER_REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
}

func ApplyOperatorEnvOverrides(c *OperatorConfig) {
	if c == nil {
		return
	}
	if v := os.Getenv("OPERATOR_LOG_LEVEL"); v != "" {
		c.Manager.LogLevel = v
	}
	if v := os.Getenv("OPERATOR_MYSQL_DSN"); v != "" {
		c.MySQL.DSN = v
	}
	if v := os.Getenv("OPERATOR_REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
}
