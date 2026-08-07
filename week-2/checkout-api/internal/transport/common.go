package transport

import (
	"encoding/json"
	"net/http"
	"time"
)

type IdempotencyRecord struct {
	Response   []byte
	StatusCode int
	Expiry     time.Time
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
