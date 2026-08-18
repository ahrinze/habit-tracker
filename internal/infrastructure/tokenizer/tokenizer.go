package tokenizer

import (
	"errors"
	"time"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Tokenizer struct {
	cfg config.Config
}

func NewTokenizer(cfg config.Config) *Tokenizer {
	return &Tokenizer{
		cfg: cfg,
	}
}

// Generate a token used to grant access to protected resources
func (t *Tokenizer) GenerateAccessToken(id uuid.UUID) (string, error) {
	secretKey := []byte(t.cfg.AccessTokenSecretKey)

	claims := jwt.RegisteredClaims{
		Subject:   id.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(t.cfg.AccessTokenLifetime)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "app",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secretKey)
}

func (t *Tokenizer) VerifyAccessToken(tokenString string) (*auth.TokenClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(t.cfg.AccessTokenSecretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("Invalid token")
	}

	return &auth.TokenClaims{
		UserID:    claims["Subject"].(uuid.UUID),
		ExpiresAt: claims["ExpiresAt"].(time.Duration),
		TokenType: auth.TokenTypeAccess,
	}, err
}

// Generate a token used to regenerate another access token
func (t *Tokenizer) GenerateRefreshToken(id uuid.UUID) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   id.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(t.cfg.RefreshTokenLifetime)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "app",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(t.cfg.AccessTokenSecretKey))
}

func (t *Tokenizer) VerifyRefreshToken(tokenString string) (*auth.TokenClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(t.cfg.RefreshTokenSecretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return &auth.TokenClaims{
		UserID:    claims["Subject"].(uuid.UUID),
		ExpiresAt: claims["ExpiresAt"].(time.Duration),
		TokenType: auth.TokenTypeRefresh,
	}, nil
}
