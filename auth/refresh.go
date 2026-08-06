package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

const refreshTokenBytes = 32

type RefreshToken struct {
	Token     string
	Hash      []byte
	ExpiresAt time.Time
}

func (i *Issuer) IssueRefresh() (RefreshToken, error) {
	buf := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return RefreshToken{}, fmt.Errorf("generate refresh token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(buf)

	return RefreshToken{
		Token:     token,
		Hash:      i.HashRefresh(token),
		ExpiresAt: time.Now().Add(i.refreshTTL),
	}, nil
}

func (i *Issuer) HashRefresh(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
