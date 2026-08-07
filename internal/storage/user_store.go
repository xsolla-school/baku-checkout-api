package storage

import (
	"checkout-api/internal/models"
	"context"
	"time"
)

// CreateUser inserts a new user into the database
func (s *PostgresStore) CreateUser(ctx context.Context, email, password string) error {
	// Insert the user. If the email already exists, Postgres will return an error due to the UNIQUE constraint.
	q := Query{DBTX: s.pool}
	_, err := q.InsertUser(ctx, email, []byte(password))
	return err
}

func (s *PostgresStore) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	q := Query{DBTX: s.pool}
	err := q.GetUserByEmail(ctx, email).Scan(&user.ID, &user.Email, &user.Hash)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	q := Query{DBTX: s.pool}
	_, err := q.InsertRefreshToken(ctx, token, userID, expiresAt)
	return err
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var rt models.RefreshToken
	q := Query{DBTX: s.pool}
	err := q.GetRefreshToken(ctx, token).Scan(&rt.Token, &rt.UserID, &rt.ExpiresAt, &rt.IsActive)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, token string) error {
	q := Query{DBTX: s.pool}
	_, err := q.RevokeRefreshToken(ctx, token)
	return err
}
