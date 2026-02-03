package config

import (
	"bytes"
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

// Load*FromFile: read YAML -> ${ENV} expand -> decode (KnownFields) -> env overrides -> defaults -> validate

func LoadGatewayFromFile(path string) (*GatewayConfig, error) {
	var c GatewayConfig
	if err := loadYAML(path, &c); err != nil {
		return nil, err
	}
	ApplyGatewayEnvOverrides(&c) // optional
	ApplyGatewayDefaults(&c)
	if err := ValidateGateway(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func LoadAdminFromFile(path string) (*AdminConfig, error) {
	var c AdminConfig
	if err := loadYAML(path, &c); err != nil {
		return nil, err
	}
	ApplyAdminEnvOverrides(&c)
	ApplyAdminDefaults(&c)
	if err := ValidateAdmin(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func LoadWorkerFromFile(path string) (*WorkerConfig, error) {
	var c WorkerConfig
	if err := loadYAML(path, &c); err != nil {
		return nil, err
	}
	ApplyWorkerEnvOverrides(&c)
	ApplyWorkerDefaults(&c)
	if err := ValidateWorker(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func LoadOperatorFromFile(path string) (*OperatorConfig, error) {
	var c OperatorConfig
	if err := loadYAML(path, &c); err != nil {
		return nil, err
	}
	ApplyOperatorEnvOverrides(&c)
	ApplyOperatorDefaults(&c)
	if err := ValidateOperator(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func loadYAML(path string, out any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}
	expanded, err := expandEnv(b)
	if err != nil {
		return fmt.Errorf("expand env: %w", err)
	}

	dec := yaml.NewDecoder(bytes.NewReader(expanded))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("decode yaml: %w", err)
	}
	return nil
}

// expandEnv replaces ${VAR} with environment variable value if present.
// If VAR is missing, it keeps the original token to avoid silently converting to empty.
func expandEnv(in []byte) ([]byte, error) {
	re := regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	out := re.ReplaceAllFunc(in, func(m []byte) []byte {
		sub := re.FindSubmatch(m)
		if len(sub) != 2 {
			return m
		}
		key := string(sub[1])
		val, ok := os.LookupEnv(key)
		if !ok {
			return m
		}
		return []byte(val)
	})
	return out, nil
}
