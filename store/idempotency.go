package store

import (
	"checkout-api/models"
	"database/sql"
	"log"
	"time"
)

func (store *Store) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
	query := `SELECT status_code, response_body, created_at FROM idempotency_records WHERE key = $1`

	rec := &models.IdempotencyRecord{}
	err := store.db.QueryRow(query, key).Scan(&rec.StatusCode, &rec.ResponseBody, &rec.CreatedAt)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Printf("Error fetching idempotency record: %v", err)
		}
		return nil
	}

	if time.Since(rec.CreatedAt) > 24*time.Hour {
		_, _ = store.db.Exec(`DELETE FROM idempotency_records WHERE key = $1`, key)
		return nil
	}

	return rec
}

func (store *Store) SaveIdempotencyRecord(key string, statusCode int, body []byte) {
	query := `
		INSERT INTO idempotency_records (key, status_code, response_body, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE 
		SET status_code = EXCLUDED.status_code, 
		    response_body = EXCLUDED.response_body, 
		    created_at = EXCLUDED.created_at`

	_, err := store.db.Exec(query, key, statusCode, body, time.Now())
	if err != nil {
		log.Printf("Failed to save idempotency record: %v", err)
	}
}
