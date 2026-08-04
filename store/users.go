package store

import (
	"context"
	"fmt"
)

func (s *Store) SignUp(ctx context.Context, username string, password string) error {
	query := `
		INSERT INTO users (username, password)
		VALUES ($1, $2)
	`

	if _, err := s.pool.Exec(ctx, query, username, password); err != nil {
		return fmt.Errorf("%w: failed to insert user", err)
	}

	return nil
}
