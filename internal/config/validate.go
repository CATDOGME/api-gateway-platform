package config

import (
	"errors"
	"fmt"
)

func ValidateGateway(c *GatewayConfig) error {
	if c == nil {
		return errors.New("nil gateway config")
	}
	if c.Server.Addr == "" {
		return fmt.Errorf("server.addr is empty")
	}
	// dsn/redis 允许用 ${ENV}，可能启动前才注入；这里只做非强制校验
	if c.Gateway.Headers.RequestID.Header == "" {
		return fmt.Errorf("gateway.headers.request_id.header is empty")
	}
	if c.Gateway.Headers.APIKey.Header == "" {
		return fmt.Errorf("gateway.headers.api_key.header is empty")
	}
	if c.Gateway.Limits.DependencyFailureMode != "" &&
		c.Gateway.Limits.DependencyFailureMode != "fail_open" &&
		c.Gateway.Limits.DependencyFailureMode != "fail_close" {
		return fmt.Errorf("gateway.limits.dependency_failure_mode must be fail_open or fail_close")
	}
	return nil
}

func ValidateAdmin(c *AdminConfig) error {
	if c == nil {
		return errors.New("nil admin config")
	}
	if c.Server.Addr == "" {
		return fmt.Errorf("server.addr is empty")
	}
	if c.Admin.Auth.Type != "" && c.Admin.Auth.Type != "basic" && c.Admin.Auth.Type != "jwt" {
		return fmt.Errorf("admin.auth.type must be basic or jwt")
	}
	return nil
}

func ValidateWorker(c *WorkerConfig) error {
	if c == nil {
		return errors.New("nil worker config")
	}
	if c.AuditWorker.Stream.StreamKey == "" {
		// YAML 里这个是必须项（否则 worker 不知道消费哪个 stream）
		return fmt.Errorf("audit_worker.stream.stream_key is empty")
	}
	if c.AuditWorker.Stream.Group == "" {
		return fmt.Errorf("audit_worker.stream.group is empty")
	}
	if c.AuditWorker.Stream.Consumer == "" {
		return fmt.Errorf("audit_worker.stream.consumer is empty")
	}
	return nil
}

func ValidateOperator(c *OperatorConfig) error {
	if c == nil {
		return errors.New("nil operator config")
	}
	if c.Kubernetes.Namespace == "" {
		return fmt.Errorf("operator.kubernetes.namespace is empty")
	}
	return nil
}
