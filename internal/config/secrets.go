package config

import (
	"os"
)

// Secret 加载策略（可选）：env/file
// v0：只提供接口与最小实现，避免到处写 os.Getenv。

type SecretSource interface {
	Get(name string) (string, bool)
}

type EnvSecrets struct{}

func (EnvSecrets) Get(name string) (string, bool) {
	return os.LookupEnv(name)
}
