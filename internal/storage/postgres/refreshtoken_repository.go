package redis

import (
	"checkout-api/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	
	"github.com/redis/go-redis/v9"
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

// Store stores a refresh token in Redis with TTL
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
	
	// Store the token with TTL
	pipe.Set(ctx, r.key(token), data, ttl)
	
	// Add to user's token list (for easy revocation of all tokens)
	pipe.SAdd(ctx, r.userKey(userID), token)
	
	// Set expiry on the user's token set as well
	pipe.Expire(ctx, r.userKey(userID), ttl)
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("store refresh token: %w", err)
	}
	
	return nil
}

// Get retrieves a refresh token from Redis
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
	
	// Check if expired (additional safety beyond Redis TTL)
	if time.Now().After(rt.ExpiresAt) {
		return nil, ErrRefreshTokenExpired
	}
	
	return &rt, nil
}

// Delete removes a refresh token from Redis
func (r *RefreshTokenRepository) Delete(ctx context.Context, token string) error {
	pipe := r.rdb.Pipeline()
	
	// Get token first to know user_id
	data, err := r.rdb.Get(ctx, r.key(token)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil // Already gone
		}
		return fmt.Errorf("get token for deletion: %w", err)
	}
	
	var rt models.RefreshToken
	if err := json.Unmarshal(data, &rt); err != nil {
		return fmt.Errorf("unmarshal token for deletion: %w", err)
	}
	
	pipe.Del(ctx, r.key(token))
	pipe.SRem(ctx, r.userKey(rt.UserID), token)
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}
	
	return nil
}

// DeleteAllUserTokens revokes all refresh tokens for a user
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
	
	// Delete all token keys
	for _, token := range tokens {
		pipe.Del(ctx, r.key(token))
	}
	
	// Delete the user's token set
	pipe.Del(ctx, r.userKey(userID))
	
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete user tokens: %w", err)
	}
	
	return nil
}

// Rotate deactivates an old refresh token and creates a new one
func (r *RefreshTokenRepository) Rotate(ctx context.Context, oldToken string, userID int, ttl time.Duration) (string, error) {
	// Generate new secure token
	newToken, err := GenerateSecureToken(32) // 32 bytes = 256 bits
	if err != nil {
		return "", err
	}
	
	// Delete old token
	if err := r.Delete(ctx, oldToken); err != nil {
		return "", fmt.Errorf("delete old token: %w", err)
	}
	
	// Store new token
	if err := r.Store(ctx, newToken, userID, ttl); err != nil {
		return "", fmt.Errorf("store new token: %w", err)
	}
	
	return newToken, nil
}