package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"hash"
)

func HMACSHA256(key []byte) hash.Hash {
	return hmac.New(sha256.New, key)
}

func HMACSHA256Sum(key []byte, data []byte) []byte {
	h := HMACSHA256(key)
	_, _ = h.Write(data)
	return h.Sum(nil)
}

// Base64RawURLEncode 用于 token/id 等（无 padding）
func Base64RawURLEncode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func RandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	return b, err
}

// ConstantTimeEqual 用于比较签名/密钥，避免时序侧信道（hmac.Equal 本身常量时间）。
func ConstantTimeEqual(a, b []byte) bool {
	return hmac.Equal(a, b)
}
