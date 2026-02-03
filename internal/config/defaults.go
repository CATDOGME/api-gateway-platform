package config

// Apply*Defaults：把 0 值补全为生产可用默认值（不覆盖用户显式配置）

func ApplyGatewayDefaults(c *GatewayConfig) {
	if c == nil {
		return
	}

	if c.Server.Addr == "" {
		c.Server.Addr = ":8080"
	}
	if c.Server.ReadHeaderTimeoutMS == 0 {
		c.Server.ReadHeaderTimeoutMS = 2000
	}
	if c.Server.IdleTimeoutMS == 0 {
		c.Server.IdleTimeoutMS = 60000
	}

	if c.Shutdown.GracePeriodMS == 0 {
		c.Shutdown.GracePeriodMS = 15000
	}

	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}
	// enable_access_log 默认 true（你 YAML 里也倾向开启）
	// 若用户没配置，保持 true
	// bool 默认 false 无法区分“未配置”；此处以 YAML 常规为准：不强制改动
	if c.Logging.Sanitize.MaskChar == "" {
		c.Logging.Sanitize.MaskChar = "*"
	}
	if c.Logging.Sanitize.KeepLast == 0 {
		c.Logging.Sanitize.KeepLast = 4
	}

	if c.Observability.Metrics.Path == "" {
		c.Observability.Metrics.Path = "/metrics"
	}
	if c.Observability.Pprof.PathPrefix == "" {
		c.Observability.Pprof.PathPrefix = "/debug/pprof"
	}

	if c.MySQL.MaxOpenConns == 0 {
		c.MySQL.MaxOpenConns = 80
	}
	if c.MySQL.MaxIdleConns == 0 {
		c.MySQL.MaxIdleConns = 40
	}
	if c.MySQL.ConnMaxLifetimeMS == 0 {
		c.MySQL.ConnMaxLifetimeMS = 600000
	}
	if c.MySQL.ConnMaxIdleTimeMS == 0 {
		c.MySQL.ConnMaxIdleTimeMS = 300000
	}

	if c.Redis.DialTimeoutMS == 0 {
		c.Redis.DialTimeoutMS = 500
	}
	if c.Redis.ReadTimeoutMS == 0 {
		c.Redis.ReadTimeoutMS = 500
	}
	if c.Redis.WriteTimeoutMS == 0 {
		c.Redis.WriteTimeoutMS = 500
	}
	if c.Redis.PoolSize == 0 {
		c.Redis.PoolSize = 100
	}

	if c.Gateway.Headers.RequestID.Header == "" {
		c.Gateway.Headers.RequestID.Header = "X-Request-Id"
	}
	if c.Gateway.Headers.APIKey.Header == "" {
		c.Gateway.Headers.APIKey.Header = "X-Api-Key"
	}
	if c.Gateway.Headers.Tenant.Header == "" {
		c.Gateway.Headers.Tenant.Header = "X-Tenant-Id"
	}
	if c.Gateway.Headers.Canary.Header == "" {
		c.Gateway.Headers.Canary.Header = "X-Canary"
	}

	if c.Gateway.Limits.BodyMaxBytes == 0 {
		c.Gateway.Limits.BodyMaxBytes = 1 << 20
	}
	if c.Gateway.Limits.TimeoutMS == 0 {
		c.Gateway.Limits.TimeoutMS = 3000
	}
	if c.Gateway.Limits.DependencyFailureMode == "" {
		c.Gateway.Limits.DependencyFailureMode = "fail_close"
	}

	if c.Gateway.Proxy.UpstreamTimeoutMS == 0 {
		c.Gateway.Proxy.UpstreamTimeoutMS = 2500
	}
	// transport defaults
	if c.Gateway.Proxy.Transport.MaxIdleConns == 0 {
		c.Gateway.Proxy.Transport.MaxIdleConns = 4096
	}
	if c.Gateway.Proxy.Transport.MaxIdleConnsPerHost == 0 {
		c.Gateway.Proxy.Transport.MaxIdleConnsPerHost = 256
	}
	if c.Gateway.Proxy.Transport.IdleConnTimeoutMS == 0 {
		c.Gateway.Proxy.Transport.IdleConnTimeoutMS = 90000
	}
	if c.Gateway.Proxy.Transport.TLSHandshakeTimeoutMS == 0 {
		c.Gateway.Proxy.Transport.TLSHandshakeTimeoutMS = 3000
	}
	if c.Gateway.Proxy.Transport.ExpectContinueTimeoutMS == 0 {
		c.Gateway.Proxy.Transport.ExpectContinueTimeoutMS = 1000
	}

	if c.Gateway.Policy.BootstrapFrom == "" {
		c.Gateway.Policy.BootstrapFrom = "redis"
	}
	if c.Gateway.Policy.Notify.Mode == "" {
		c.Gateway.Policy.Notify.Mode = "pubsub"
	}
	if c.Gateway.Policy.Notify.Channel == "" {
		c.Gateway.Policy.Notify.Channel = "policy:version"
	}
	if c.Gateway.Policy.Snapshot.KeyPrefix == "" {
		c.Gateway.Policy.Snapshot.KeyPrefix = "policy:snapshot:"
	}
	if c.Gateway.Policy.Snapshot.Compression == "" {
		c.Gateway.Policy.Snapshot.Compression = "none"
	}
	if c.Gateway.Policy.LocalCache.TTLMS == 0 {
		c.Gateway.Policy.LocalCache.TTLMS = 30000
	}

	// feature flags/ratelimit/quota/audit defaults
	if c.Gateway.FeatureFlags.DefaultCanaryMode == "" {
		c.Gateway.FeatureFlags.DefaultCanaryMode = "hash_by_key"
	}
	if c.Gateway.RateLimit.DefaultQPS == 0 {
		c.Gateway.RateLimit.DefaultQPS = 100
	}
	if c.Gateway.RateLimit.DefaultBurst == 0 {
		c.Gateway.RateLimit.DefaultBurst = 200
	}
	if c.Gateway.RateLimit.KeyPrefix == "" {
		c.Gateway.RateLimit.KeyPrefix = "rate:"
	}
	if c.Gateway.RateLimit.StateTTLMS == 0 {
		c.Gateway.RateLimit.StateTTLMS = 60000
	}

	if c.Gateway.Quota.Window == "" {
		c.Gateway.Quota.Window = "daily"
	}
	if c.Gateway.Quota.DefaultDaily == 0 {
		c.Gateway.Quota.DefaultDaily = 100000
	}
	if c.Gateway.Quota.KeyPrefix == "" {
		c.Gateway.Quota.KeyPrefix = "quota:"
	}

	if c.Gateway.Audit.Stream.StreamKey == "" {
		c.Gateway.Audit.Stream.StreamKey = "audit:stream"
	}
	if c.Gateway.Audit.Stream.MaxLenApprox == 0 {
		c.Gateway.Audit.Stream.MaxLenApprox = 200000
	}
	if c.Gateway.Audit.Stream.OnEnqueueFail == "" {
		c.Gateway.Audit.Stream.OnEnqueueFail = "drop"
	}
}

func ApplyAdminDefaults(c *AdminConfig) {
	if c == nil {
		return
	}
	if c.Server.Addr == "" {
		c.Server.Addr = ":8081"
	}
	if c.Shutdown.GracePeriodMS == 0 {
		c.Shutdown.GracePeriodMS = 15000
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}
	if c.Observability.Metrics.Path == "" {
		c.Observability.Metrics.Path = "/metrics"
	}
	if c.MySQL.MaxOpenConns == 0 {
		c.MySQL.MaxOpenConns = 40
	}
	if c.MySQL.MaxIdleConns == 0 {
		c.MySQL.MaxIdleConns = 20
	}
	if c.Redis.PoolSize == 0 {
		c.Redis.PoolSize = 50
	}
	if c.Admin.Auth.Type == "" {
		c.Admin.Auth.Type = "basic"
	}
	if c.Admin.Publish.Notify.Mode == "" {
		c.Admin.Publish.Notify.Mode = "pubsub"
	}
	if c.Admin.Publish.Notify.Channel == "" {
		c.Admin.Publish.Notify.Channel = "policy:version"
	}
	if c.Admin.Publish.Snapshot.KeyPrefix == "" {
		c.Admin.Publish.Snapshot.KeyPrefix = "policy:snapshot:"
	}
	if c.Admin.Publish.Snapshot.Compression == "" {
		c.Admin.Publish.Snapshot.Compression = "none"
	}
	if c.Admin.Publish.Versioning.Mode == "" {
		c.Admin.Publish.Versioning.Mode = "time_ms"
	}
	if c.Admin.Publish.Versioning.KeepHistory == 0 {
		c.Admin.Publish.Versioning.KeepHistory = 200
	}
}

func ApplyWorkerDefaults(c *WorkerConfig) {
	if c == nil {
		return
	}
	if c.Shutdown.GracePeriodMS == 0 {
		c.Shutdown.GracePeriodMS = 15000
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}
	if c.Observability.Metrics.Path == "" {
		c.Observability.Metrics.Path = "/metrics"
	}

	if c.AuditWorker.Stream.Group == "" {
		c.AuditWorker.Stream.Group = "audit-worker"
	}
	if c.AuditWorker.Stream.Consumer == "" {
		c.AuditWorker.Stream.Consumer = "c-1"
	}
	if c.AuditWorker.Stream.BlockMS == 0 {
		c.AuditWorker.Stream.BlockMS = 2000
	}
	if c.AuditWorker.Stream.Count == 0 {
		c.AuditWorker.Stream.Count = 100
	}
	if c.AuditWorker.Stream.ClaimIdleMS == 0 {
		c.AuditWorker.Stream.ClaimIdleMS = 60000
	}
	if c.AuditWorker.Stream.ClaimBatch == 0 {
		c.AuditWorker.Stream.ClaimBatch = 200
	}
	if c.AuditWorker.Writer.BatchSize == 0 {
		c.AuditWorker.Writer.BatchSize = 200
	}
	if c.AuditWorker.Writer.FlushIntervalMS == 0 {
		c.AuditWorker.Writer.FlushIntervalMS = 1000
	}
	if c.AuditWorker.Writer.TableStrategy == "" {
		c.AuditWorker.Writer.TableStrategy = "daily"
	}
	if c.AuditWorker.Writer.BackoffMS == 0 {
		c.AuditWorker.Writer.BackoffMS = 50
	}
}

func ApplyOperatorDefaults(c *OperatorConfig) {
	if c == nil {
		return
	}
	if c.Manager.MetricsAddr == "" {
		c.Manager.MetricsAddr = ":8082"
	}
	if c.Manager.HealthProbeAddr == "" {
		c.Manager.HealthProbeAddr = ":8083"
	}
	if c.Manager.LeaderElectionID == "" {
		c.Manager.LeaderElectionID = "api-gateway-platform-operator"
	}
	if c.Manager.LogLevel == "" {
		c.Manager.LogLevel = "info"
	}
	if c.Kubernetes.Namespace == "" {
		c.Kubernetes.Namespace = "gateway-system"
	}
	if c.Sync.Mode == "" {
		c.Sync.Mode = "mysql_redis"
	}
	if c.Sync.DebounceMS == 0 {
		c.Sync.DebounceMS = 200
	}
	if c.Publish.Notify.Mode == "" {
		c.Publish.Notify.Mode = "pubsub"
	}
	if c.Publish.Notify.Channel == "" {
		c.Publish.Notify.Channel = "policy:version"
	}
	if c.Publish.Snapshot.KeyPrefix == "" {
		c.Publish.Snapshot.KeyPrefix = "policy:snapshot:"
	}
	if c.Publish.Snapshot.Compression == "" {
		c.Publish.Snapshot.Compression = "none"
	}
}
