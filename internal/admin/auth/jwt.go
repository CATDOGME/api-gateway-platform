package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenManager：JWT 发行/校验
type TokenManager interface {
	Sign(user *AdminUser) (string, error)
	Verify(token string) (*AdminClaims, error)
}

type AdminClaims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"uname"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type HMACTokenManager struct {
	secret []byte
	ttl    time.Duration
	issuer string
}

func NewHMACTokenManager(secret string, ttl time.Duration, issuer string) *HMACTokenManager {
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	return &HMACTokenManager{
		secret: []byte(secret),
		ttl:    ttl,
		issuer: issuer,
	}
}

func (m *HMACTokenManager) Sign(user *AdminUser) (string, error) {
	if user == nil || user.ID <= 0 {
		return "", errors.New("invalid user")
	}
	if len(m.secret) == 0 {
		return "", errors.New("empty jwt secret")
	}
	now := time.Now()
	claims := AdminClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}
	tk := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tk.SignedString(m.secret)
}

func (m *HMACTokenManager) Verify(token string) (*AdminClaims, error) {
	if token == "" {
		return nil, errors.New("empty token")
	}
	if len(m.secret) == 0 {
		return nil, errors.New("empty jwt secret")
	}
	var claims AdminClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	return &claims, nil
}
