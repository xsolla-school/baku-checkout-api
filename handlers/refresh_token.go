package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// accessTokenTTL is how long an issued JWT stays valid.
const accessTokenTTL = 15 * time.Minute

// generateRefreshToken returns a cryptographically random token
// (32 bytes, base64url-encoded, no padding) suitable for use as a refresh token.
func generateRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashToken returns the hex-encoded SHA-256 digest of a raw refresh token.
// Only the hash is ever persisted, so a leaked DB dump does not expose usable tokens.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// signJWT issues a short-lived HS256 access token with the user ID as the subject.
func signJWT(userID int) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		Subject:   strconv.Itoa(userID),
		IssuedAt:  jwt.NewNumericDate(now),
	})

	return token.SignedString([]byte(SigningSecret))
}
