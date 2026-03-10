package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"api-gateway-platform/internal/repo"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AdminAuthService struct {
	adminUserRepo repo.AdminUserRepository
	jwtSecret     []byte
	jwtIssuer     string
	jwtTTL        time.Duration
}

type AdminClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type AdminLoginResult struct {
	Token string
	User  *repo.AdminUser
}

func NewAdminAuthService(
	adminUserRepo repo.AdminUserRepository,
	jwtSecret string,
	jwtIssuer string,
	jwtTTL time.Duration,
) *AdminAuthService {
	return &AdminAuthService{
		adminUserRepo: adminUserRepo,
		jwtSecret:     []byte(jwtSecret),
		jwtIssuer:     jwtIssuer,
		jwtTTL:        jwtTTL,
	}
}

func (s *AdminAuthService) Login(ctx context.Context, username, password string) (*AdminLoginResult, error) {
	if s == nil || s.adminUserRepo == nil || len(s.jwtSecret) == 0 {
		return nil, errors.New("admin auth service not configured")
	}
	username = trimSpace(username)
	password = trimSpace(password)
	if username == "" || password == "" {
		return nil, repo.ErrInvalidArgument
	}

	u, err := s.adminUserRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	// 按你现在 admin_users.status 的语义，先约定 active 才能登录
	if u.Status != "active" {
		return nil, fmt.Errorf("admin user is not active")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	token, err := s.signToken(u.ID, u.Username)
	if err != nil {
		return nil, err
	}

	return &AdminLoginResult{
		Token: token,
		User:  u,
	}, nil
}

func (s *AdminAuthService) ParseToken(tokenString string) (*AdminClaims, error) {
	if s == nil || len(s.jwtSecret) == 0 {
		return nil, errors.New("admin auth service not configured")
	}
	tokenString = trimSpace(tokenString)
	if tokenString == "" {
		return nil, repo.ErrInvalidArgument
	}

	token, err := jwt.ParseWithClaims(tokenString, &AdminClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*AdminClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func (s *AdminAuthService) GetCurrentUser(ctx context.Context, userID int64) (*repo.AdminUser, error) {
	if s == nil || s.adminUserRepo == nil {
		return nil, errors.New("admin auth service not configured")
	}
	if userID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	return s.adminUserRepo.GetByID(ctx, userID)
}

func (s *AdminAuthService) signToken(userID int64, username string) (string, error) {
	now := time.Now()
	claims := AdminClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtIssuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtTTL)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func trimSpace(s string) string {
	// 避免再额外引 strings 也行；你也可以换成 strings.TrimSpace
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 {
		last := s[len(s)-1]
		if last != ' ' && last != '\n' && last != '\t' && last != '\r' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}
