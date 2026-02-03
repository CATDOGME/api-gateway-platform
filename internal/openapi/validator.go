package openapi

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// ValidateSpec 仅做基本语法校验（YAML 可解析）。
// 真正的 OpenAPI 语义校验后续接入。
func ValidateSpec(raw []byte) error {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(false)
	var v any
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("openapi yaml decode: %w", err)
	}
	return nil
}
