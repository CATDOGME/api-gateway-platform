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
	// HTTP 监听地址，默认网关走 8080
	listen := flag.String("listen", ":8080", "HTTP listen address for gateway")
	flag.Parse()

	// 根 ctx + 信号取消
	root := context.Background()
	ctx, cancel := bootstrap.WithSignalCancel(root)
	defer cancel()

	// v0：使用零值 config，内部使用本地友好默认值（本地 MySQL/Redis）
	// 后续接入 gateway.yaml 时，通过真正的 config 替换这里即可。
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

	// 包装为 DepsWithConfig；Cfg 目前为空，路由内可通过 nil 判定使用 env 默认。
	depsWithCfg := &bootstrap.DepsWithConfig{
		Deps: deps,
		Cfg:  nil,
	}

	// 构建 Gin Engine（网关路由）
	engine := apirouter.NewGatewayEngine(depsWithCfg)

	// HTTP server；ServerConfig 只使用 Addr 字段，超时等在内部有默认值。
	srvCfg := config.ServerConfig{
		Addr: *listen,
	}
	srv := bootstrap.NewHTTPServerWithDeps(srvCfg, engine)

	// 优雅退出
	if err := bootstrap.ServeWithGracefulShutdown(ctx, deps.Logger, srv, 15*time.Second); err != nil {
		log.Fatalf("gateway server exited with error: %v", err)
	}
}
