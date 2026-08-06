package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrRefreshTokenInvalid = errors.New("refresh token is not usable")

func (s *Store) CreateRefreshToken(ctx context.Context, userID int, hash []byte, expiresAt time.Time) error {
	if _, err := s.query.InsertRefreshToken(ctx, userID, hash, expiresAt); err != nil {
		return fmt.Errorf("%w: failed to insert refresh token", err)
	}

	return nil
}

func (s *Store) RotateRefreshToken(ctx context.Context, oldHash, newHash []byte, expiresAt time.Time) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%w: failed to begin transaction", err)
	}
	defer tx.Rollback(ctx)

	q := NewQuery(tx)

	var (
		id        int
		userID    int
		expires   time.Time
		revokedAt *time.Time
	)

	err = q.GetRefreshTokenForUpdate(ctx, oldHash).
		Scan(&id, &userID, &expires, &revokedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrRefreshTokenInvalid
	}
	if err != nil {
		return 0, fmt.Errorf("%w: failed to load refresh token", err)
	}

	if revokedAt != nil {
		if _, err := q.RevokeUserRefreshTokens(ctx, userID); err != nil {
			return 0, fmt.Errorf("%w: failed to revoke reused token family", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, fmt.Errorf("%w: failed to commit family revocation", err)
		}
		return 0, ErrRefreshTokenInvalid
	}

	if time.Now().After(expires) {
		return 0, ErrRefreshTokenInvalid
	}

	if _, err := q.RevokeRefreshToken(ctx, id); err != nil {
		return 0, fmt.Errorf("%w: failed to revoke rotated token", err)
	}

	if _, err := q.InsertRefreshToken(ctx, userID, newHash, expiresAt); err != nil {
		return 0, fmt.Errorf("%w: failed to insert rotated token", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%w: failed to commit token rotation", err)
	}

	return userID, nil
}
