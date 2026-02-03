// Package config 提供四个进程（gateway/admin/worker/operator）的配置结构、默认值、校验与加载。
// 约定：
// 1) YAML 使用 yaml tag，并开启 KnownFields(true)，防止拼错字段导致静默失效。
// 2) 支持 ${ENV} 形式环境变量展开（仅在变量存在时替换；不存在则保留 token）。
// 3) Load*FromFile 顺序：read -> expand env -> decode -> env override(可选) -> defaults -> validate。
package config
