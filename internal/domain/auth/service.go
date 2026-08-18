package auth

import (
	"context"
	"strings"

	"github.com/ahrinze/habit-tracker/internal/infrastructure/logger"
)

type AuthService struct {
	user      UserRepository
	auth      AuthRepository
	session   SessionRepository
	tokenizer Tokenizer
	hasher    Hasher
}

type LoginRequest struct {
	Username string
	Password string
}

type LoginResponse struct {
	User         *User
	RefreshToken string
	AccessToken  string
}

func NewAuthService(user UserRepository, auth AuthRepository, session SessionRepository, tokenizer Tokenizer, hasher Hasher) *AuthService {
	return &AuthService{
		user:      user,
		auth:      auth,
		session:   session,
		tokenizer: tokenizer,
		hasher:    hasher,
	}
}

func (a *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Normalize username
	username := strings.ToLower(strings.TrimSpace(req.Username))

	// Validate request data
	if username == "" {
		return nil, ErrUsernameMissing
	}

	if req.Password == "" {
		return nil, ErrPasswordMissing
	}

	// Find user by username
	user, err := a.user.FindUserByUsername(ctx, username)
	if err != nil {
		return nil, ErrInvalidCredential
	}

	// Find password by userID
	auth, err := a.auth.FindUserbyID(ctx, user.ID)
	if err != nil {
		return nil, ErrInvalidCredential
	}
	passwordHash := auth.PasswordHash

	// Compare password
	if err := a.hasher.Compare(passwordHash, req.Password); err != nil {
		return nil, ErrInvalidCredential
	}

	// Generate access tokens
	accessToken, err := a.tokenizer.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, err
	}

	// Generate refresh tokens
	refreshToken, err := a.tokenizer.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	logger.New().Info(refreshToken)

	// Persist session
	if err := a.session.CreateSession(ctx, user.ID, refreshToken); err != nil {
		logger.New().Error(err.Error())
		return nil, err
	}

	return &LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
