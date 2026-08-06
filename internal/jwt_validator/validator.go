package jwt_validator

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Secret holds the JWT signing key securely
var Secret string

type contextKey string

const userIDKey contextKey = "userID"

// GenerateCSPRNGToken creates a cryptographically secure random string
func GenerateCSPRNGToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// WithAuth is a middleware wrapper for our http.HandlerFunc routes
func WithAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			http.Error(w, "Unauthorized: Missing or invalid token format", http.StatusUnauthorized)
			return
		}

		tokenString := authHeader[7:]
		var claims jwt.RegisteredClaims

		token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(Secret), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Unauthorized: Invalid token", http.StatusUnauthorized)
			return
		}

		userID, err := strconv.Atoi(claims.Subject)
		if err != nil {
			http.Error(w, "Unauthorized: Invalid user ID in token", http.StatusUnauthorized)
			return
		}

		// Securely inject the verified userID into the request context
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		handler(w, r.WithContext(ctx))
	}
}

// UserIDFromContext safely extracts the user ID from the request context
func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	return userID, ok
}
