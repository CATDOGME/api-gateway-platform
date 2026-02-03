package config

import "time"

// ---------- Common ----------

type ServerConfig struct {
	Addr                string `yaml:"addr"`
	ReadHeaderTimeoutMS int    `yaml:"read_header_timeout_ms"`
	ReadTimeoutMS       int    `yaml:"read_timeout_ms"`
	WriteTimeoutMS      int    `yaml:"write_timeout_ms"`
	IdleTimeoutMS       int    `yaml:"idle_timeout_ms"`
}

func (s ServerConfig) ReadHeaderTimeout() time.Duration {
	return time.Duration(s.ReadHeaderTimeoutMS) * time.Millisecond
}
func (s ServerConfig) ReadTimeout() time.Duration {
	return time.Duration(s.ReadTimeoutMS) * time.Millisecond
}
func (s ServerConfig) WriteTimeout() time.Duration {
	return time.Duration(s.WriteTimeoutMS) * time.Millisecond
}
func (s ServerConfig) IdleTimeout() time.Duration {
	return time.Duration(s.IdleTimeoutMS) * time.Millisecond
}

type ShutdownConfig struct {
	GracePeriodMS int `yaml:"grace_period_ms"`
}

func (s ShutdownConfig) GracePeriod() time.Duration {
	return time.Duration(s.GracePeriodMS) * time.Millisecond
}

type LoggingSanitizeConfig struct {
	Enabled  bool   `yaml:"enabled"`
	MaskChar string `yaml:"mask_char"`
	KeepLast int    `yaml:"keep_last"`
}

type LoggingConfig struct {
	Level           string                `yaml:"level"`             // debug/info/warn/error
	Format          string                `yaml:"format"`            // json/console
	EnableAccessLog bool                  `yaml:"enable_access_log"` // gateway/admin optional
	Sanitize        LoggingSanitizeConfig `yaml:"sanitize"`
}

type MetricsConfig struct {
	Enabled    bool     `yaml:"enabled"`
	Addr       string   `yaml:"addr"` // worker may expose on separate addr
	Path       string   `yaml:"path"`
	AllowCIDRs []string `yaml:"allow_cidrs"`
}

type PprofConfig struct {
	Enabled    bool     `yaml:"enabled"`
	PathPrefix string   `yaml:"path_prefix"`
	AllowCIDRs []string `yaml:"allow_cidrs"`
}

type ObservabilityConfig struct {
	Metrics MetricsConfig `yaml:"metrics"`
	Pprof   PprofConfig   `yaml:"pprof"`
}

type MySQLConfig struct {
	DSN               string `yaml:"dsn"`
	MaxOpenConns      int    `yaml:"max_open_conns"`
	MaxIdleConns      int    `yaml:"max_idle_conns"`
	ConnMaxLifetimeMS int    `yaml:"conn_max_lifetime_ms"`
	ConnMaxIdleTimeMS int    `yaml:"conn_max_idle_time_ms"`
}

func (m MySQLConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(m.ConnMaxLifetimeMS) * time.Millisecond
}
func (m MySQLConfig) ConnMaxIdleTime() time.Duration {
	return time.Duration(m.ConnMaxIdleTimeMS) * time.Millisecond
}

type RedisConfig struct {
	Addr           string `yaml:"addr"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	DB             int    `yaml:"db"`
	DialTimeoutMS  int    `yaml:"dial_timeout_ms"`
	ReadTimeoutMS  int    `yaml:"read_timeout_ms"`
	WriteTimeoutMS int    `yaml:"write_timeout_ms"`
	PoolSize       int    `yaml:"pool_size"`
}

func (r RedisConfig) DialTimeout() time.Duration {
	return time.Duration(r.DialTimeoutMS) * time.Millisecond
}
func (r RedisConfig) ReadTimeout() time.Duration {
	return time.Duration(r.ReadTimeoutMS) * time.Millisecond
}
func (r RedisConfig) WriteTimeout() time.Duration {
	return time.Duration(r.WriteTimeoutMS) * time.Millisecond
}

// ---------- Gateway ----------

type GatewayHeadersConfig struct {
	RequestID struct {
		Header            string `yaml:"header"`
		GenerateIfMissing bool   `yaml:"generate_if_missing"`
	} `yaml:"request_id"`

	APIKey struct {
		Header string `yaml:"header"`
	} `yaml:"api_key"`

	Tenant struct {
		Header string `yaml:"header"`
	} `yaml:"tenant"`

	Canary struct {
		Header string `yaml:"header"`
	} `yaml:"canary"`
}

type GatewayCORSConfig struct {
	Enabled      bool     `yaml:"enabled"`
	AllowOrigins []string `yaml:"allow_origins"`
	AllowMethods []string `yaml:"allow_methods"`
	AllowHeaders []string `yaml:"allow_headers"`
}

type GatewayOverloadConfig struct {
	Enabled     bool `yaml:"enabled"`
	MaxInFlight int  `yaml:"max_in_flight"`
}

type GatewayLimitsConfig struct {
	BodyMaxBytes          int64                 `yaml:"body_max_bytes"`
	TimeoutMS             int                   `yaml:"timeout_ms"`
	DependencyFailureMode string                `yaml:"dependency_failure_mode"` // fail_open/fail_close
	Overload              GatewayOverloadConfig `yaml:"overload"`
}

func (l GatewayLimitsConfig) Timeout() time.Duration {
	return time.Duration(l.TimeoutMS) * time.Millisecond
}

type GatewayProxyTransportConfig struct {
	MaxIdleConns            int `yaml:"max_idle_conns"`
	MaxIdleConnsPerHost     int `yaml:"max_idle_conns_per_host"`
	IdleConnTimeoutMS       int `yaml:"idle_conn_timeout_ms"`
	TLSHandshakeTimeoutMS   int `yaml:"tls_handshake_timeout_ms"`
	ExpectContinueTimeoutMS int `yaml:"expect_continue_timeout_ms"`
}

func (t GatewayProxyTransportConfig) IdleConnTimeout() time.Duration {
	return time.Duration(t.IdleConnTimeoutMS) * time.Millisecond
}
func (t GatewayProxyTransportConfig) TLSHandshakeTimeout() time.Duration {
	return time.Duration(t.TLSHandshakeTimeoutMS) * time.Millisecond
}
func (t GatewayProxyTransportConfig) ExpectContinueTimeout() time.Duration {
	return time.Duration(t.ExpectContinueTimeoutMS) * time.Millisecond
}

type GatewayProxyRetryConfig struct {
	Enabled     bool `yaml:"enabled"`
	MaxAttempts int  `yaml:"max_attempts"`
	BackoffMS   int  `yaml:"backoff_ms"`
}

func (r GatewayProxyRetryConfig) Backoff() time.Duration {
	return time.Duration(r.BackoffMS) * time.Millisecond
}

type GatewayProxyConfig struct {
	UpstreamTimeoutMS            int                         `yaml:"upstream_timeout_ms"`
	PassThroughUpstreamErrorBody bool                        `yaml:"pass_through_upstream_error_body"`
	Transport                    GatewayProxyTransportConfig `yaml:"transport"`
	Retry                        GatewayProxyRetryConfig     `yaml:"retry"`
}

func (p GatewayProxyConfig) UpstreamTimeout() time.Duration {
	return time.Duration(p.UpstreamTimeoutMS) * time.Millisecond
}

type GatewayPolicyNotifyConfig struct {
	Mode    string `yaml:"mode"`    // pubsub/stream
	Channel string `yaml:"channel"` // pubsub channel
}

type GatewayPolicySnapshotConfig struct {
	KeyPrefix   string `yaml:"key_prefix"`
	Compression string `yaml:"compression"` // none/gzip
}

type GatewayPolicyLocalCacheConfig struct {
	TTLMS int `yaml:"ttl_ms"`
}

func (c GatewayPolicyLocalCacheConfig) TTL() time.Duration {
	return time.Duration(c.TTLMS) * time.Millisecond
}

type GatewayPolicyConfig struct {
	BootstrapFrom string                        `yaml:"bootstrap_from"` // redis/mysql
	Notify        GatewayPolicyNotifyConfig     `yaml:"notify"`
	Snapshot      GatewayPolicySnapshotConfig   `yaml:"snapshot"`
	LocalCache    GatewayPolicyLocalCacheConfig `yaml:"local_cache"`
}

type GatewayAPIKeyAuthConfig struct {
	Enabled     bool `yaml:"enabled"`
	CacheTTLMS  int  `yaml:"cache_ttl_ms"`
	DBTimeoutMS int  `yaml:"db_timeout_ms"`
}

func (a GatewayAPIKeyAuthConfig) CacheTTL() time.Duration {
	return time.Duration(a.CacheTTLMS) * time.Millisecond
}
func (a GatewayAPIKeyAuthConfig) DBTimeout() time.Duration {
	return time.Duration(a.DBTimeoutMS) * time.Millisecond
}

type GatewayJWTAuthConfig struct {
	Enabled bool   `yaml:"enabled"`
	Issuer  string `yaml:"issuer"`
	JWKSURL string `yaml:"jwks_url"`
}

type GatewayAuthConfig struct {
	APIKey GatewayAPIKeyAuthConfig `yaml:"api_key"`
	JWT    GatewayJWTAuthConfig    `yaml:"jwt"`
}

type GatewayACLConfig struct {
	Enabled    bool `yaml:"enabled"`
	CacheTTLMS int  `yaml:"cache_ttl_ms"`
}

func (a GatewayACLConfig) CacheTTL() time.Duration {
	return time.Duration(a.CacheTTLMS) * time.Millisecond
}

type GatewayFeatureFlagsConfig struct {
	Enabled           bool   `yaml:"enabled"`
	DefaultCanaryMode string `yaml:"default_canary_mode"` // hash_by_key/header/tenant
}

type GatewayRateLimitConfig struct {
	Enabled             bool   `yaml:"enabled"`
	DefaultQPS          int    `yaml:"default_qps"`
	DefaultBurst        int    `yaml:"default_burst"`
	KeyPrefix           string `yaml:"key_prefix"`
	StateTTLMS          int    `yaml:"state_ttl_ms"`
	DegradeOnRedisError bool   `yaml:"degrade_on_redis_error"`
}

func (r GatewayRateLimitConfig) StateTTL() time.Duration {
	return time.Duration(r.StateTTLMS) * time.Millisecond
}

type GatewayQuotaConfig struct {
	Enabled             bool   `yaml:"enabled"`
	DefaultDaily        int64  `yaml:"default_daily"`
	Window              string `yaml:"window"` // daily/hourly
	KeyPrefix           string `yaml:"key_prefix"`
	DegradeOnRedisError bool   `yaml:"degrade_on_redis_error"`
}

type GatewayAuditStreamConfig struct {
	Enabled       bool   `yaml:"enabled"`
	StreamKey     string `yaml:"stream_key"`
	MaxLenApprox  int64  `yaml:"maxlen_approx"`
	OnEnqueueFail string `yaml:"on_enqueue_fail"` // drop/retry-block
}

type GatewayAuditConfig struct {
	Enabled bool                     `yaml:"enabled"`
	Stream  GatewayAuditStreamConfig `yaml:"stream"`
}

type GatewayOpenAPIConfig struct {
	Enabled          bool    `yaml:"enabled"`
	SpecPath         string  `yaml:"spec_path"`
	ValidateRequest  bool    `yaml:"validate_request"`
	ValidateResponse bool    `yaml:"validate_response"`
	SampleRate       float64 `yaml:"sample_rate"`
}

type GatewayRuntimeConfig struct {
	Headers      GatewayHeadersConfig      `yaml:"headers"`
	CORS         GatewayCORSConfig         `yaml:"cors"`
	Limits       GatewayLimitsConfig       `yaml:"limits"`
	Proxy        GatewayProxyConfig        `yaml:"proxy"`
	Policy       GatewayPolicyConfig       `yaml:"policy"`
	Auth         GatewayAuthConfig         `yaml:"auth"`
	ACL          GatewayACLConfig          `yaml:"acl"`
	FeatureFlags GatewayFeatureFlagsConfig `yaml:"feature_flags"`
	RateLimit    GatewayRateLimitConfig    `yaml:"ratelimit"`
	Quota        GatewayQuotaConfig        `yaml:"quota"`
	Audit        GatewayAuditConfig        `yaml:"audit"`
	OpenAPI      GatewayOpenAPIConfig      `yaml:"openapi"`
}

type GatewayConfig struct {
	Server        ServerConfig         `yaml:"server"`
	Shutdown      ShutdownConfig       `yaml:"shutdown"`
	Logging       LoggingConfig        `yaml:"logging"`
	Observability ObservabilityConfig  `yaml:"observability"`
	MySQL         MySQLConfig          `yaml:"mysql"`
	Redis         RedisConfig          `yaml:"redis"`
	Gateway       GatewayRuntimeConfig `yaml:"gateway"`
}

// ---------- Admin ----------

type AdminBasicAuthConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type AdminJWTAuthConfig struct {
	Issuer      string `yaml:"issuer"`
	HMACSecret  string `yaml:"hmac_secret"`
	TokenTTLMS  int    `yaml:"token_ttl_ms"`
	RBACEnabled bool   `yaml:"rbac_enabled"`
}

func (j AdminJWTAuthConfig) TokenTTL() time.Duration {
	return time.Duration(j.TokenTTLMS) * time.Millisecond
}

type AdminAuthConfig struct {
	Type  string               `yaml:"type"` // basic/jwt
	Basic AdminBasicAuthConfig `yaml:"basic"`
	JWT   AdminJWTAuthConfig   `yaml:"jwt"`
}

type AdminPublishNotifyConfig struct {
	Mode      string `yaml:"mode"`       // pubsub/stream
	Channel   string `yaml:"channel"`    // pubsub channel
	StreamKey string `yaml:"stream_key"` // stream key if mode=stream
}

type AdminPublishSnapshotConfig struct {
	KeyPrefix            string `yaml:"key_prefix"`
	Compression          string `yaml:"compression"` // none/gzip
	WriteSnapshotToRedis bool   `yaml:"write_snapshot_to_redis"`
	StrictValidate       bool   `yaml:"strict_validate"`
}

type AdminPublishVersioningConfig struct {
	Mode        string `yaml:"mode"`         // time_ms/db_auto_inc/snowflake
	KeepHistory int    `yaml:"keep_history"` // retention policy for versions
}

type AdminPublishConfig struct {
	Notify     AdminPublishNotifyConfig     `yaml:"notify"`
	Snapshot   AdminPublishSnapshotConfig   `yaml:"snapshot"`
	Versioning AdminPublishVersioningConfig `yaml:"versioning"`
}

type AdminOpenAPIConfig struct {
	Enabled            bool   `yaml:"enabled"`
	SpecPath           string `yaml:"spec_path"`
	CompatCheckEnabled bool   `yaml:"compat_check_enabled"`
}

type AdminRuntimeConfig struct {
	Auth    AdminAuthConfig    `yaml:"auth"`
	Publish AdminPublishConfig `yaml:"publish"`
	OpenAPI AdminOpenAPIConfig `yaml:"openapi"`
}

type AdminConfig struct {
	Server        ServerConfig        `yaml:"server"`
	Shutdown      ShutdownConfig      `yaml:"shutdown"`
	Logging       LoggingConfig       `yaml:"logging"`
	Observability ObservabilityConfig `yaml:"observability"`
	MySQL         MySQLConfig         `yaml:"mysql"`
	Redis         RedisConfig         `yaml:"redis"`
	Admin         AdminRuntimeConfig  `yaml:"admin"`
}

// ---------- Worker (audit) ----------

type AuditWorkerDLQConfig struct {
	Enabled    bool   `yaml:"enabled"`
	StreamKey  string `yaml:"stream_key"`
	MaxRetries int    `yaml:"max_retries"`
}

type AuditWorkerStreamConfig struct {
	StreamKey   string               `yaml:"stream_key"`
	Group       string               `yaml:"group"`
	Consumer    string               `yaml:"consumer"`
	BlockMS     int                  `yaml:"block_ms"`
	Count       int64                `yaml:"count"`
	ClaimIdleMS int                  `yaml:"claim_idle_ms"`
	ClaimBatch  int64                `yaml:"claim_batch"`
	DLQ         AuditWorkerDLQConfig `yaml:"dlq"`
}

func (s AuditWorkerStreamConfig) Block() time.Duration {
	return time.Duration(s.BlockMS) * time.Millisecond
}
func (s AuditWorkerStreamConfig) ClaimIdle() time.Duration {
	return time.Duration(s.ClaimIdleMS) * time.Millisecond
}

type AuditWorkerWriterConfig struct {
	BatchSize       int    `yaml:"batch_size"`
	FlushIntervalMS int    `yaml:"flush_interval_ms"`
	TableStrategy   string `yaml:"table_strategy"` // daily/single
	BackoffMS       int    `yaml:"backoff_ms"`
}

func (w AuditWorkerWriterConfig) FlushInterval() time.Duration {
	return time.Duration(w.FlushIntervalMS) * time.Millisecond
}
func (w AuditWorkerWriterConfig) Backoff() time.Duration {
	return time.Duration(w.BackoffMS) * time.Millisecond
}

type AuditWorkerRuntimeConfig struct {
	Stream AuditWorkerStreamConfig `yaml:"stream"`
	Writer AuditWorkerWriterConfig `yaml:"writer"`
}

type WorkerConfig struct {
	Shutdown      ShutdownConfig           `yaml:"shutdown"`
	Logging       LoggingConfig            `yaml:"logging"`
	Observability ObservabilityConfig      `yaml:"observability"`
	MySQL         MySQLConfig              `yaml:"mysql"`
	Redis         RedisConfig              `yaml:"redis"`
	AuditWorker   AuditWorkerRuntimeConfig `yaml:"audit_worker"`
}

// ---------- Operator (optional) ----------

type OperatorManagerConfig struct {
	MetricsAddr      string `yaml:"metrics_addr"`
	HealthProbeAddr  string `yaml:"health_probe_addr"`
	LeaderElection   bool   `yaml:"leader_election"`
	LeaderElectionID string `yaml:"leader_election_id"`
	LogLevel         string `yaml:"log_level"`
}

type OperatorKubernetesConfig struct {
	Namespace       string   `yaml:"namespace"`
	WatchNamespaces []string `yaml:"watch_namespaces"`
}

type OperatorSyncConfig struct {
	Mode            string `yaml:"mode"` // mysql_redis/redis_only/mysql_only
	PublishOnChange bool   `yaml:"publish_on_change"`
	DebounceMS      int    `yaml:"debounce_ms"`
}

func (s OperatorSyncConfig) Debounce() time.Duration {
	return time.Duration(s.DebounceMS) * time.Millisecond
}

type OperatorPublishNotifyConfig struct {
	Mode    string `yaml:"mode"`
	Channel string `yaml:"channel"`
}

type OperatorPublishSnapshotConfig struct {
	KeyPrefix            string `yaml:"key_prefix"`
	Compression          string `yaml:"compression"`
	WriteSnapshotToRedis bool   `yaml:"write_snapshot_to_redis"`
}

type OperatorPublishValidationConfig struct {
	Strict             bool `yaml:"strict"`
	FailPublishOnError bool `yaml:"fail_publish_on_error"`
}

type OperatorPublishConfig struct {
	Notify     OperatorPublishNotifyConfig     `yaml:"notify"`
	Snapshot   OperatorPublishSnapshotConfig   `yaml:"snapshot"`
	Validation OperatorPublishValidationConfig `yaml:"validation"`
}

type OperatorConfig struct {
	Manager    OperatorManagerConfig    `yaml:"manager"`
	Kubernetes OperatorKubernetesConfig `yaml:"kubernetes"`
	Sync       OperatorSyncConfig       `yaml:"sync"`
	MySQL      MySQLConfig              `yaml:"mysql"`
	Redis      RedisConfig              `yaml:"redis"`
	Publish    OperatorPublishConfig    `yaml:"publish"`
}
