package types

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
)

// ID：平台内部统一 ID 类型（v0 用随机 16 bytes 的 base32）。
type ID string

func NewID() (ID, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	enc = strings.ToLower(enc)
	return ID(enc), nil
}

func MustID() ID {
	id, err := NewID()
	if err != nil {
		panic(err)
	}
	return id
}
