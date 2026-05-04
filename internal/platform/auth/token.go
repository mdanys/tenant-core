package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/config"
	"github.com/acme/tenantcore/internal/domain"
)

type TokenManager interface {
	IssueTokens(userID, organizationID string, role domain.Role) (TokenPair, error)
	ParseAccessToken(raw string) (*TokenClaims, error)
	ParseRefreshToken(raw string) (*TokenClaims, error)
	HashOpaqueToken(value string) string
}

type TokenPair struct {
	AccessToken           string        `json:"access_token"`
	RefreshToken          string        `json:"refresh_token"`
	AccessTokenExpiresIn  time.Duration `json:"access_token_expires_in"`
	RefreshTokenExpiresIn time.Duration `json:"refresh_token_expires_in"`
}

type TokenClaims struct {
	UserID         string      `json:"uid"`
	OrganizationID string      `json:"org_id"`
	Role           domain.Role `json:"role"`
	JTI            string      `json:"jti"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	cfg config.JWTConfig
}

func NewJWTManager(cfg config.JWTConfig) *JWTManager {
	return &JWTManager{cfg: cfg}
}

func (m *JWTManager) IssueTokens(userID, organizationID string, role domain.Role) (TokenPair, error) {
	accessJTI := uuid.NewString()
	refreshJTI := uuid.NewString()
	now := time.Now().UTC()

	accessClaims := TokenClaims{
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           role,
		JTI:            accessJTI,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.cfg.Issuer,
			Subject:   userID,
			Audience:  []string{"tenantcore-api"},
			ExpiresAt: jwt.NewNumericDate(now.Add(m.cfg.AccessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        accessJTI,
		},
	}

	refreshClaims := TokenClaims{
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           role,
		JTI:            refreshJTI,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.cfg.Issuer,
			Subject:   userID,
			Audience:  []string{"tenantcore-refresh"},
			ExpiresAt: jwt.NewNumericDate(now.Add(m.cfg.RefreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        refreshJTI,
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)

	signedAccess, err := accessToken.SignedString([]byte(m.cfg.AccessSecret))
	if err != nil {
		return TokenPair{}, err
	}

	signedRefresh, err := refreshToken.SignedString([]byte(m.cfg.RefreshSecret))
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:           signedAccess,
		RefreshToken:          signedRefresh,
		AccessTokenExpiresIn:  m.cfg.AccessTTL,
		RefreshTokenExpiresIn: m.cfg.RefreshTTL,
	}, nil
}

func (m *JWTManager) ParseAccessToken(raw string) (*TokenClaims, error) {
	return m.parse(raw, m.cfg.AccessSecret)
}

func (m *JWTManager) ParseRefreshToken(raw string) (*TokenClaims, error) {
	return m.parse(raw, m.cfg.RefreshSecret)
}

func (m *JWTManager) parse(raw string, secret string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(raw, &TokenClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func (m *JWTManager) HashOpaqueToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
