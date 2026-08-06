package service

import (
	"checkout-api/internal/auth"
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthStore interface {
	SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

func (s *Service) RefreshToken(ctx context.Context, rawRefreshToken string) (*models.AuthResponse, error) {

	hashToken := auth.HashToken(rawRefreshToken, s.cfg.RefreshSecret)

	storedToken, err := s.store.GetRefreshToken(ctx, hashToken)

	if err != nil {
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	if storedToken.Revoked {
		return nil, fmt.Errorf("refresh token is revoked")
	}

	if time.Now().After(storedToken.ExpiresAt) {
		return nil, errors.New("refresh token has expired, please login again")
	}

	if err := s.store.RevokeRefreshToken(ctx, hashToken); err != nil {
		return nil, fmt.Errorf("old token cannot be revoked: %w", err)
	}

	newAccessToken, err := auth.GenerateAccessToken(
		storedToken.UserID,
		s.cfg.JWTSecret,
		15,
	)
	if err != nil {
		return nil, fmt.Errorf("new access token cannot be generated: %w", err)
	}

	newRawRefreshToken, newHashedToken, err := auth.GenerateRefreshToken(s.cfg.RefreshSecret)
	if err != nil {
		return nil, fmt.Errorf("new refresh token cannot be generated: %w", err)
	}

	newExpiresAt := time.Now().Add(7 * 24 * time.Hour)
	err = s.store.SaveRefreshToken(ctx, storedToken.UserID, newHashedToken, newExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("new refresh token cannot be saved: %w", err)
	}

	return &models.AuthResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRawRefreshToken,
	}, nil
}

func (s *Service) SignUp(ctx context.Context, user *models.User) error {

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("password cannot be hashed: %w", err)
	}

	user.Password = string(hashedPassword)

	err = s.store.CreateUser(ctx, user)
	if err != nil {
		return fmt.Errorf("user cannot be created: %w", err)
	}

	return nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*models.AuthResponse, error) {

	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("email or password is incorrect")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("email or password is incorrect")
	}

	accessToken, err := auth.GenerateAccessToken(user.ID, s.cfg.JWTSecret, 15)
	if err != nil {
		return nil, fmt.Errorf("access token cannot be generated: %w", err)
	}

	rawRefreshToken, hashedToken, err := auth.GenerateRefreshToken(s.cfg.RefreshSecret)
	if err != nil {
		return nil, fmt.Errorf("refresh token cannot be generated: %w", err)
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := s.store.SaveRefreshToken(ctx, user.ID, hashedToken, expiresAt); err != nil {
		return nil, fmt.Errorf("refresh token cannot be saved: %w", err)
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
	}, nil
}
