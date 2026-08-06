package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

const RefreshTokenTTL = 7 * 24 * time.Hour

func GenerateRefreshToken() (string, error) {
	buf := make([]byte, 32) // allocate 32 bytes
	// fills buf with random bytes
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	// convert byte array into a readable string (raw url encoding removes padding and uses - or _)
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashRefreshToken(token string) string {
	// converts string to a byte array
	sum := sha256.Sum256([]byte(token))
	// hexadecimal encoding (string) of the refresh token
	return hex.EncodeToString(sum[:]) //* [:] turns sum array into a slice (all elements)
}
