package services

import (
	"checkout-api/internal/auth"
	"checkout-api/internal/models"
	"checkout-api/internal/storage/postgres"
	redis2 "checkout-api/internal/storage/redis"
	"context"
	"errors"
	"fmt"
	"time"
)
type UserStore interface {
	CreateUser(ctx context.Context, email string, passwordHash []byte) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type RefreshTokenStore interface {
	Store(ctx context.Context, token string, userID int, ttl time.Duration) error
	Get(ctx context.Context, token string) (*models.RefreshToken, error)
	Delete(ctx context.Context, token string) error
	DeleteAllUserTokens(ctx context.Context, userID int) error
	Rotate(ctx context.Context, oldToken string, userID int, ttl time.Duration) (string, error)
}
var (
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrEmailAlreadyExists   = errors.New("email already registered")
	ErrInvalidRefreshToken  = errors.New("invalid refresh token")
	ErrRefreshTokenExpired  = errors.New("refresh token expired")
)

type AuthService struct {
	users     UserStore
	refresh   RefreshTokenStore
	tm        *auth.TokenManager
}

func NewAuthService(users UserStore, refresh RefreshTokenStore, tm *auth.TokenManager, ) *AuthService {
	return &AuthService{
		users:   users,
		refresh: refresh,
		tm:      tm,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (string, string, *models.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", "", nil, fmt.Errorf("hash password: %w", err)
	}
	
	user, err := s.users.CreateUser(ctx, email, hash)
	if err != nil {
		if errors.Is(err, postgres.ErrEmailTaken) {
			return "", "", nil, ErrEmailAlreadyExists
		}
		return "", "", nil, fmt.Errorf("create user: %w", err)
	}
	
	accessToken, refreshToken, err := s.issueTokens(ctx, user.ID)
	if err != nil {
		return "", "", nil, err
	}
	
	return accessToken, refreshToken, user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, *models.User, error) {
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return "", "", nil, ErrInvalidCredentials
		}
		return "", "", nil, fmt.Errorf("get user: %w", err)
	}
	
	if err := auth.ComparePassword(user.Password, password); err != nil {
		return "", "", nil, ErrInvalidCredentials
	}
	
	accessToken, refreshToken, err := s.issueTokens(ctx, user.ID)
	if err != nil {
		return "", "", nil, err
	}
	
	return accessToken, refreshToken, user, nil
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (string, string, error) {
	rt, err := s.refresh.Get(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, postgres.ErrRefreshTokenNotFound) {
			return "", "", ErrInvalidRefreshToken
		}
		if errors.Is(err, postgres.ErrRefreshTokenExpired) {
			return "", "", ErrRefreshTokenExpired
		}
		return "", "", fmt.Errorf("get refresh token: %w", err)
	}
	
	newRefreshToken, err := s.refresh.Rotate(ctx, refreshToken, rt.UserID, s.tm.GetRefreshTTL())
	if err != nil {
		return "", "", fmt.Errorf("rotate refresh token: %w", err)
	}
	
	accessToken, err := s.tm.IssueAccessToken(rt.UserID)
	if err != nil {
		return "", "", fmt.Errorf("issue access token: %w", err)
	}
	
	return accessToken, newRefreshToken, nil
}

func (s *AuthService) RevokeAllUserTokens(ctx context.Context, userID int) error {
	return s.refresh.DeleteAllUserTokens(ctx, userID)
}

func (s *AuthService) issueTokens(ctx context.Context, userID int) (string, string, error) {
	refreshToken, err := redis2.GenerateSecureToken(32)
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	
	ttl := s.tm.GetRefreshTTL()
	if err := s.refresh.Store(ctx, refreshToken, userID, ttl); err != nil {
		return "", "", fmt.Errorf("store refresh token: %w", err)
	}
	
	accessToken, err := s.tm.IssueAccessToken(userID)
	if err != nil {
		return "", "", fmt.Errorf("issue access token: %w", err)
	}
	
	return accessToken, refreshToken, nil
}