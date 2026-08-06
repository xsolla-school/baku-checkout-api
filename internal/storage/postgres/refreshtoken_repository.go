package postgres

import (
	"checkout-api/internal/models"
	"checkout-api/internal/storage/redis"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenExpired  = errors.New("refresh token expired")
)

type RefreshTokenRepository struct {
	rdb *redis.Client
}

func NewRefreshTokenRepository(rdb *redis.Client) *RefreshTokenRepository {
	return &RefreshTokenRepository{rdb: rdb}
}

func (r *RefreshTokenRepository) key(token string) string {
	return fmt.Sprintf("refresh_token:%s", token)
}

func (r *RefreshTokenRepository) userKey(userID int) string {
	return fmt.Sprintf("user_refresh_tokens:%d", userID)
}

func (r *RefreshTokenRepository) Store(ctx context.Context, token string, userID int, ttl time.Duration) error {
	now := time.Now()
	rt := models.RefreshToken{
		Token:     token,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	
	data, err := json.Marshal(rt)
	if err != nil {
		return fmt.Errorf("marshal refresh token: %w", err)
	}
	
	pipe := r.rdb.Pipeline()
	pipe.Set(ctx, r.key(token), data, ttl)
	pipe.SAdd(ctx, r.userKey(userID), token)
	pipe.Expire(ctx, r.userKey(userID), ttl)
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("store refresh token: %w", err)
	}
	
	return nil
}

func (r *RefreshTokenRepository) Get(ctx context.Context, token string) (*models.RefreshToken, error) {
	data, err := r.rdb.Get(ctx, r.key(token)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, fmt.Errorf("get refresh token: %w", err)
	}
	
	var rt models.RefreshToken
	if err := json.Unmarshal(data, &rt); err != nil {
		return nil, fmt.Errorf("unmarshal refresh token: %w", err)
	}
	
	if time.Now().After(rt.ExpiresAt) {
		return nil, ErrRefreshTokenExpired
	}
	
	return &rt, nil
}

func (r *RefreshTokenRepository) Delete(ctx context.Context, token string) error {
	data, err := r.rdb.Get(ctx, r.key(token)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return fmt.Errorf("get token for deletion: %w", err)
	}
	
	var rt models.RefreshToken
	if err := json.Unmarshal(data, &rt); err != nil {
		return fmt.Errorf("unmarshal token for deletion: %w", err)
	}
	
	pipe := r.rdb.Pipeline()
	pipe.Del(ctx, r.key(token))
	pipe.SRem(ctx, r.userKey(rt.UserID), token)
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}
	
	return nil
}

func (r *RefreshTokenRepository) DeleteAllUserTokens(ctx context.Context, userID int) error {
	tokens, err := r.rdb.SMembers(ctx, r.userKey(userID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return fmt.Errorf("get user tokens: %w", err)
	}
	
	if len(tokens) == 0 {
		return nil
	}
	
	pipe := r.rdb.Pipeline()
	for _, token := range tokens {
		pipe.Del(ctx, r.key(token))
	}
	pipe.Del(ctx, r.userKey(userID))
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete user tokens: %w", err)
	}
	
	return nil
}

func (r *RefreshTokenRepository) Rotate(ctx context.Context, oldToken string, userID int, ttl time.Duration) (string, error) {
	newToken, err := redis.GenerateSecureToken(32)
	if err != nil {
		return "", err
	}
	
	if err := r.Delete(ctx, oldToken); err != nil {
		return "", fmt.Errorf("delete old token: %w", err)
	}
	
	if err := r.Store(ctx, newToken, userID, ttl); err != nil {
		return "", fmt.Errorf("store new token: %w", err)
	}
	
	return newToken, nil
}