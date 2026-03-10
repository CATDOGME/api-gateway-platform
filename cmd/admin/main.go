package main

import (
	"context"
	"flag"
	"log"
	"time"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/config"
	apirouter "api-gateway-platform/internal/router"
)

func main() {
	// 管理面通常单独端口，默认 8081
	listen := flag.String("listen", ":8081", "HTTP listen address for admin API")
	flag.Parse()

	root := context.Background()
	ctx, cancel := bootstrap.WithSignalCancel(root)
	defer cancel()

	loggerCfg := config.LoggingConfig{}
	mysqlCfg := config.MySQLConfig{}
	redisCfg := config.RedisConfig{}
	obsCfg := config.ObservabilityConfig{}
	adminCfg := config.AdminConfig{}

	deps, err := bootstrap.BuildCommonDeps(ctx, loggerCfg, mysqlCfg, redisCfg, obsCfg)
	if err != nil {
		log.Fatalf("build common deps failed: %v", err)
	}
	defer func() {
		_ = deps.Close(context.Background())
	}()

	depsWithCfg := &bootstrap.DepsWithConfig[config.AdminConfig]{
		Deps: deps,
		Cfg:  &adminCfg,
	}

	// 管理面 Gin Engine（/healthz /readyz /metrics + admin API）
	engine := apirouter.NewAdminEngine(depsWithCfg)

	srvCfg := config.ServerConfig{
		Addr: *listen,
	}
	srv := bootstrap.NewHTTPServerWithDeps(srvCfg, engine)

	if err := bootstrap.ServeWithGracefulShutdown(ctx, deps.Logger, srv, 15*time.Second); err != nil {
		log.Fatalf("admin server exited with error: %v", err)
	}
}
