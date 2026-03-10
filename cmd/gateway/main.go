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
	// 配置文件路径
	configPath := flag.String("config", "configs/gateway.yaml", "path to gateway config file")
	// 可选覆盖监听地址
	listen := flag.String("listen", "", "override HTTP listen address for gateway")
	flag.Parse()

	root := context.Background()
	ctx, cancel := bootstrap.WithSignalCancel(root)
	defer cancel()

	// 1) 加载 gateway 配置
	cfg := &config.GatewayConfig{}
	if err, _ := config.LoadGatewayFromFile(*configPath); err != nil {
		log.Fatalf("load gateway config failed: %v", err)
	}
	config.ApplyGatewayDefaults(cfg)
	if err := config.ValidateGateway(cfg); err != nil {
		log.Fatalf("validate gateway config failed: %v", err)
	}

	// 2) 命令行优先覆盖监听地址
	if *listen != "" {
		cfg.Server.Addr = *listen
	}

	// 3) 初始化公共依赖
	deps, err := bootstrap.BuildCommonDeps(
		ctx,
		cfg.Logging,
		cfg.MySQL,
		cfg.Redis,
		cfg.Observability,
	)
	if err != nil {
		log.Fatalf("build common deps failed: %v", err)
	}
	defer func() {
		_ = deps.Close(context.Background())
	}()

	// 4) 包装为带配置的依赖
	depsWithCfg := &bootstrap.DepsWithConfig[config.GatewayConfig]{
		Deps: deps,
		Cfg:  cfg,
	}

	// 5) 构建 Gin Engine
	engine := apirouter.NewGatewayEngine(depsWithCfg)

	// 6) 构建 HTTP server
	srv := bootstrap.NewHTTPServerWithDeps(cfg.Server, engine)

	// 7) 优雅退出
	if err := bootstrap.ServeWithGracefulShutdown(ctx, deps.Logger, srv, 15*time.Second); err != nil {
		log.Fatalf("gateway server exited with error: %v", err)
	}
}
