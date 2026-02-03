package main

import (
	"context"
	"flag"
	"log"
	"time"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/config"
	apirouter "api-gateway-platform/internal/router"
	"api-gateway-platform/internal/worker"
)

func main() {
	// worker 的 HTTP 端口只用于探针和 metrics，默认 8082
	listen := flag.String("listen", ":8082", "HTTP listen address for audit worker probes/metrics")
	flag.Parse()

	root := context.Background()
	ctx, cancel := bootstrap.WithSignalCancel(root)
	defer cancel()

	loggerCfg := config.LoggingConfig{}
	mysqlCfg := config.MySQLConfig{}
	redisCfg := config.RedisConfig{}
	obsCfg := config.ObservabilityConfig{}

	deps, err := bootstrap.BuildCommonDeps(ctx, loggerCfg, mysqlCfg, redisCfg, obsCfg)
	if err != nil {
		log.Fatalf("build common deps failed: %v", err)
	}
	defer func() {
		_ = deps.Close(context.Background())
	}()

	depsWithCfg := &bootstrap.DepsWithConfig{
		Deps: deps,
		Cfg:  nil,
	}

	// 启动审计消费协程（内部从队列 / 表里拉任务）
	worker.StartAuditWorker(ctx, depsWithCfg)

	// HTTP 探针 + metrics
	engine := apirouter.NewWorkerEngine(depsWithCfg)

	srvCfg := config.ServerConfig{
		Addr: *listen,
	}
	srv := bootstrap.NewHTTPServerWithDeps(srvCfg, engine)

	if err := bootstrap.ServeWithGracefulShutdown(ctx, deps.Logger, srv, 15*time.Second); err != nil {
		log.Fatalf("audit-worker server exited with error: %v", err)
	}
}
