package store

import (
	"time"
)

type RefreshTokenRecord struct {
	ID        int
	UserID    int
	Token     string
	ExpiresAt time.Time
	Revoked   bool
}

func (store *Store) SaveRefreshToken(userID int, token string, expiresAt time.Time) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)`
	_, err := store.db.Exec(query, userID, token, expiresAt)
	return err
}

func (store *Store) GetRefreshToken(token string) (*RefreshTokenRecord, error) {
	query := `
		SELECT id, user_id, token, expires_at, revoked 
		FROM refresh_tokens 
		WHERE token = $1`

	rec := &RefreshTokenRecord{}
	err := store.db.QueryRow(query, token).Scan(
		&rec.ID,
		&rec.UserID,
		&rec.Token,
		&rec.ExpiresAt,
		&rec.Revoked,
	)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func (store *Store) RevokeRefreshToken(token string) error {
	query := `UPDATE refresh_tokens SET revoked = true WHERE token = $1`
	_, err := store.db.Exec(query, token)
	return err
}
