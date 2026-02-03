api-gateway-platform/
├── go.mod
├── go.sum
├── README.md
├── Makefile
├── LICENSE
├── .gitignore
├── configs/
│   ├── gateway.yaml
│   ├── admin.yaml
│   ├── worker.yaml
│   ├── operator.yaml
│   └── policy.sample.yaml
├── cmd/
│   ├── gateway/
│   │   └── main.go
│   ├── admin/
│   │   └── main.go
│   ├── audit-worker/
│   │   └── main.go
│   └── operator/
│       └── main.go
├── internal/
│   ├── config/  **
│   │   ├── config.go                 # 结构体定义（gateway/admin/worker/operator）
│   │   ├── defaults.go               # Apply*Defaults
│   │   ├── validate.go               # Validate*
│   │   ├── loader_yaml.go            # YAML 读取 + KnownFields + env expand
│   │   ├── loader_env.go             # 环境变量覆盖（可选）
│   │   ├── secrets.go                # Secret 加载策略：env/file（可选）
│   │   ├── flags.go                  # cmd 参数解析（可选）
│   │   └── doc.go                    # 约定说明（包注释/示例）
│   ├── bootstrap/  **
│   │   ├── deps.go                   # logger/mysql/redis/registry 初始化
│   │   ├── logger.go                 # zap 构建（格式/level）
│   │   ├── mysql.go                  # mysql open/ping/pool
│   │   ├── redis.go                  # redis client/ping/pool
│   │   ├── metrics.go                # prometheus registry 初始化与 collectors
│   │   ├── httpserver.go             # http.Server 构造（timeouts）
│   │   ├── lifecycle.go              # Signal ctx + graceful shutdown
│   │   └── readiness.go              # 依赖探测（db/redis）readyz（可选）
│   ├── logging/  **
│   │   ├── logger.go                 # logger 封装（With fields）
│   │   ├── fields.go                 # 统一字段名：rid/tenant/key/route/upstream
│   │   ├── accesslog.go              # access log 编码器（结构化）
│   │   └── sanitize.go               # 脱敏（apikey/token）
│   ├── metrics/  **
│   │   ├── metrics.go                # 指标定义（counter/histogram/gauge）
│   │   ├── http_middleware.go        # HTTP 指标中间件
│   │   ├── collectors.go             # go/process/db/redis collectors（可选）
│   │   └── registry.go               # registry 注册入口
│   ├── router/  **
│   │   ├── gateway_router.go
│   │   ├── admin_router.go
│   │   ├── worker_router.go          # worker metrics http（可选）
│   │   └── middlewares.go            # middleware 装配顺序
│   ├── middleware/  **
│   │   ├── recovery.go
│   │   ├── requestid.go
│   │   ├── accesslog.go
│   │   ├── error.go                  # 统一错误输出（apperr）
│   │   ├── allowlist.go              # CIDR allowlist（/metrics /pprof）
│   │   ├── bodylimit.go              # body size 限制
│   │   ├── timeout.go                # 请求超时/ctx cancel
│   │   ├── headers.go                # 安全响应头
│   │   ├── cors.go
│   │   ├── auth_apikey.go            # 网关：API key auth
│   │   ├── acl.go                    # 网关：ACL 鉴权
│   │   ├── quota.go                  # 网关：配额
│   │   ├── ratelimit.go              # 网关：限流
│   │   ├── featureflag.go            # 网关：特性开关/灰度
│   │   ├── admin_basic_auth.go       # 管理面 basic auth
│   │   ├── admin_jwt.go              # 管理面 jwt（可选）
│   │   ├── rbac.go                   # 管理面 RBAC（可选）
│   │   ├── circuitbreaker.go         # 熔断（可选）
│   │   └── retry.go                  # 重试（可选）
│   ├── proxy/  **
│   │   ├── dispatcher.go             # route_id -> upstream
│   │   ├── reverse_proxy.go          # net/http reverse proxy 封装
│   │   ├── transport.go              # 连接池/超时/keepalive
│   │   ├── loadbalance.go            # rr/weight/hash（C档）
│   │   └── upstream_health.go        # 上游健康探测（C档）
│   ├── policy/  **
│   │   ├── types.go                  # Tenant/Key/Route/Policy/FeatureFlag 等结构
│   │   ├── snapshot.go               # immutable snapshot + atomic swap
│   │   ├── store.go                  # PolicyStore 接口
│   │   ├── builder.go                # 从 MySQL 构建快照
│   │   ├── validator.go              # 快照校验（防误杀：限流=0/路由冲突等）
│   │   ├── compiler.go               # 路由匹配编译（前缀树/regexp）
│   │   ├── canary.go                 # 灰度分桶（header/key hash）
│   │   ├── watcher_redis_pubsub.go   # 订阅 policy version（pubsub）
│   │   ├── watcher_redis_stream.go   # 订阅 policy version（stream，可选）
│   │   ├── cache_redis.go            # snapshot 写/读 redis
│   │   └── version.go                # version 结构与比较
│   ├── audit/  **
│   │   ├── event.go                  # 审计事件结构
│   │   ├── producer.go               # gateway enqueue（stream）
│   │   ├── consumer.go               # worker 消费
│   │   ├── batch_writer.go           # 批量写 mysql
│   │   ├── dlq.go                    # 死信队列（C档）
│   │   ├── retention.go              # 归档/分表策略
│   │   └── codec.go                  # event 编解码（json/msgpack 可选）
│   ├── admin/  **
│   │   ├── handler/
│   │   │   ├── tenant_handler.go
│   │   │   ├── key_handler.go
│   │   │   ├── route_handler.go
│   │   │   ├── policy_handler.go
│   │   │   ├── publish_handler.go
│   │   │   ├── audit_query_handler.go
│   │   │   ├── featureflag_handler.go
│   │   │   └── health_handler.go
│   │   ├── service/
│   │   │   ├── tenant_service.go
│   │   │   ├── key_service.go
│   │   │   ├── route_service.go
│   │   │   ├── policy_service.go
│   │   │   ├── publish_service.go
│   │   │   ├── audit_service.go
│   │   │   ├── featureflag_service.go
│   │   │   └── rbac_service.go       # C档：管理员/角色/权限
│   │   ├── auth/
│   │   │   ├── basic.go
│   │   │   ├── jwt.go
│   │   │   └── password.go           # bcrypt/argon2
│   │   └── dto/
│   │       ├── request.go
│   │       └── response.go
│   ├── gateway/  **
│   │   ├── handler/
│   │   │   ├── proxy_handler.go       # 统一入口：匹配 route -> middleware -> proxy
│   │   │   ├── builtin_healthz.go
│   │   │   ├── builtin_readyz.go
│   │   │   └── builtin_metrics.go     # 可选：统一挂载 metrics
│   │   ├── service/
│   │   │   ├── auth_service.go        # apikey meta cache + 回源
│   │   │   ├── acl_service.go         # ACL cache + 回源
│   │   │   ├── ratelimit_service.go   # 调 Lua
│   │   │   ├── quota_service.go       # 调 Lua
│   │   │   ├── audit_service.go       # enqueue
│   │   │   ├── featureflag_service.go # 灰度开关
│   │   │   └── route_service.go       # route lookup（从 snapshot）
│   │   └── guards/
│   │       ├── dependency_mode.go     # fail-open/fail-close
│   │       └── overload.go            # in-flight 过载保护（可选）
│   ├── worker/  **
│   │   ├── consumer/
│   │   │   ├── audit_stream_consumer.go
│   │   │   └── claim_pending.go
│   │   ├── writer/
│   │   │   ├── mysql_batch_writer.go
│   │   │   └── table_router.go
│   │   └── supervisor/
│   │       └── run.go                 # worker 主循环/并发控制
│   ├── repo/  **
│   │   ├── mysql.go
│   │   ├── tenant_repo.go
│   │   ├── key_repo.go
│   │   ├── route_repo.go
│   │   ├── acl_repo.go
│   │   ├── policy_repo.go
│   │   ├── policy_version_repo.go
│   │   ├── audit_repo.go
│   │   ├── admin_user_repo.go
│   │   └── featureflag_repo.go
│   ├── cache/  **
│   │   ├── redis.go
│   │   ├── keys.go
│   │   ├── apikey_cache.go
│   │   ├── acl_cache.go
│   │   ├── policy_cache.go
│   │   ├── ratelimit_lua.go
│   │   ├── quota_lua.go
│   │   └── scripts/
│   │       ├── ratelimit_token_bucket.lua
│   │       └── quota_window.lua
│   ├── security/  **
│   │   ├── ipmatcher.go
│   │   ├── crypto.go
│   │   ├── sanitizer.go
│   │   └── secrets.go
│   ├── openapi/  **
│   │   ├── generator.go
│   │   ├── validator.go
│   │   └── diff.go
│   ├── pkg/  **
│   │   ├── apperr/
│   │   │   └── apperr.go
│   │   ├── resp/
│   │   │   └── resp.go
│   │   ├── validate/
│   │   │   └── validate.go
│   │   ├── utils/
│   │   │   ├── clock.go
│   │   │   ├── hash.go
│   │   │   └── json.go
│   │   └── types/
│   │       ├── id.go
│   │       └── time.go
│   └── testsupport/  **
│       ├── fixtures/
│       │   ├── policy_snapshot.json
│       │   └── seed.sql
│       ├── testdb/
│       │   └── testdb.go
│       └── testredis/
│           └── testredis.go
├── api/  **
│   ├── openapi.yaml
│   ├── openapi.diff.md
│   └── postman_collection.json
├── web/
│   ├── package.json
│   ├── pnpm-lock.yaml
│   ├── src/
│   │   ├── main.tsx
│   │   ├── api/
│   │   ├── pages/
│   │   ├── components/
│   │   └── styles/
│   ├── public/
│   └── Dockerfile
├── scripts/
│   ├── migrate/
│   │   ├── 001_init.sql
│   │   ├── 002_admin_users.sql
│   │   ├── 003_featureflags.sql
│   │   ├── 004_audit_tables.sql
│   │   └── 005_indexes.sql
│   ├── dev/
│   │   ├── seed.sql
│   │   ├── curl_examples.sh
│   │   └── run_local.sh
│   ├── loadtest/
│   │   ├── k6_gateway_baseline.js
│   │   ├── k6_gateway_ratelimit.js
│   │   ├── k6_gateway_quota.js
│   │   ├── k6_canary.js
│   │   └── README.md
│   └── ci/
│       ├── openapi_check.sh
│       ├── lint.sh
│       ├── unit_test.sh
│       └── loadtest_smoke.sh
├── deploy/
│   ├── base/
│   │   ├── namespace.yaml
│   │   ├── gateway-deploy.yaml
│   │   ├── admin-deploy.yaml
│   │   ├── worker-deploy.yaml
│   │   ├── service.yaml
│   │   ├── ingress.yaml
│   │   ├── configmap.yaml
│   │   ├── secret.yaml
│   │   ├── hpa.yaml
│   │   ├── pdb.yaml
│   │   ├── networkpolicy.yaml
│   │   ├── promrule.yaml
│   │   └── grafana-dashboard.json
│   ├── kind/
│   │   ├── kind-config.yaml
│   │   ├── values-kind.yaml
│   │   └── install_calico.sh
│   ├── helm/
│   │   └── gateway-platform/
│   │       ├── Chart.yaml
│   │       ├── values.yaml
│   │       └── templates/
│   │           ├── _helpers.tpl
│   │           ├── deployment-gateway.yaml
│   │           ├── deployment-admin.yaml
│   │           ├── deployment-worker.yaml
│   │           ├── service.yaml
│   │           ├── ingress.yaml
│   │           ├── configmap.yaml
│   │           ├── secret.yaml
│   │           ├── hpa.yaml
│   │           ├── pdb.yaml
│   │           ├── networkpolicy.yaml
│   │           └── promrule.yaml
│   └── operator/
│       ├── crds/
│       │   ├── gatewayroutes.yaml
│       │   ├── ratelimitpolicies.yaml
│       │   ├── quotapolicies.yaml
│       │   └── apikeys.yaml
│       └── manager.yaml
├── operator/
│   ├── api/
│   │   └── v1alpha1/
│   │       ├── gatewayroute_types.go
│   │       ├── ratelimitpolicy_types.go
│   │       ├── quotapolicy_types.go
│   │       ├── apikey_types.go
│   │       └── groupversion_info.go
│   ├── controllers/
│   │   ├── gatewayroute_controller.go
│   │   ├── ratelimitpolicy_controller.go
│   │   ├── quotapolicy_controller.go
│   │   └── apikey_controller.go
│   ├── config/
│   │   ├── default/
│   │   ├── crd/
│   │   ├── manager/
│   │   ├── rbac/
│   │   └── samples/
│   ├── Dockerfile
│   └── Makefile
├── docs/
│   ├── architecture.md
│   ├── rbac.md
│   ├── mysql_schema.md
│   ├── redis_keys.md
│   ├── policies.md
│   ├── observability.md
│   ├── runbook.md
│   ├── release.md
│   ├── security.md
│   └── adr/
│       ├── 0001_failure_mode.md
│       ├── 0002_policy_snapshot.md
│       ├── 0003_rate_limit_lua.md
│       └── 0004_audit_pipeline.md
└── test/
├── integration/
│   ├── gateway_ratelimit_test.go
│   ├── gateway_quota_test.go
│   ├── policy_reload_test.go
│   └── admin_publish_test.go
├── e2e/
│   ├── kind_deploy_test.sh
│   └── canary_e2e_test.sh
└── performance/
├── baseline.md
└── results/
