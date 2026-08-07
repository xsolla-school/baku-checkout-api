package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"checkout-api/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

type RefreshTokenStore interface {
	SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	DeactivateRefreshToken(ctx context.Context, token string) error
}

type AuthService struct {
	refreshTokenStore RefreshTokenStore
	jwtSigningSecret  string
}

func NewAuthService(refreshTokenStore RefreshTokenStore, jwtSigningSecret string) *AuthService {
	return &AuthService{
		refreshTokenStore: refreshTokenStore,
		jwtSigningSecret:  jwtSigningSecret,
	}
}

func (s *AuthService) IssueJWT(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})

	return token.SignedString([]byte(s.jwtSigningSecret))
}

func (s *AuthService) CreateRefreshToken(ctx context.Context, userID int) (*models.RefreshToken, error) {
	refreshToken, err := newRefreshToken(userID)
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenStore.SaveRefreshToken(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return refreshToken, nil
}

func (s *AuthService) RotateRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	refreshToken, err := s.refreshTokenStore.GetRefreshToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("get refresh token: %w", err)
	}

	if refreshToken == nil || !refreshToken.IsActive || time.Now().After(refreshToken.ExpiresAt) {
		return nil, fmt.Errorf("rotate refresh token: %w", ErrInvalidRefreshToken)
	}

	if err := s.refreshTokenStore.DeactivateRefreshToken(ctx, token); err != nil {
		return nil, fmt.Errorf("deactivate refresh token: %w", err)
	}

	newRefreshToken, err := newRefreshToken(refreshToken.UserID)
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenStore.SaveRefreshToken(ctx, newRefreshToken); err != nil {
		return nil, fmt.Errorf("save new refresh token: %w", err)
	}

	return newRefreshToken, nil
}

func newRefreshToken(userID int) (*models.RefreshToken, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRefreshTokenGeneration, err)
	}

	return &models.RefreshToken{
		Token:     hex.EncodeToString(randomBytes),
		UserID:    userID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IsActive:  true,
	}, nil
}
