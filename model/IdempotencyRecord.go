package model

import "time"

type IdempotencyRecord struct {
	Key         string
	Response    any
	RequestBody string
	StatusCode  int
	CreatedAt   time.Time
}
