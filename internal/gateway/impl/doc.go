package impl

// impl 包是“网关实现适配层”：
// - router 层只做装配，不直接依赖具体实现细节
// - 早期可用 stub/noop 跑通链路
// - 后期逐步替换为：MySQL/Redis/PolicySnapshot/ProxyTransport 等生产实现
//
// 约定：此包提供一组 NewXxx() 构造器，供 internal/router/gateway_router.go 使用。
