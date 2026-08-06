package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "userID"

// RequireAuth is a middleware that validates an Authorization: Bearer <jwt>
// header (HS256, signed with SigningSecret) and injects the authenticated
// user ID into the request context for the wrapped handler.
func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authorizationHeader := r.Header.Get("Authorization")
		if authorizationHeader == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		scheme := "bearer "
		if len(authorizationHeader) < len(scheme) || !strings.EqualFold(scheme, authorizationHeader[:len(scheme)]) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		userJWT := authorizationHeader[len(scheme):]
		var claims jwt.RegisteredClaims
		_, err := jwt.ParseWithClaims(
			userJWT,
			&claims,
			func(t *jwt.Token) (any, error) {
				return []byte(SigningSecret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
		)
		if err != nil {
			fmt.Printf("failed to parse jwt %q", err.Error())
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		userID, err := strconv.Atoi(claims.Subject)
		if err != nil {
			fmt.Printf("failed to parse jwt %q", err.Error())
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

// UserIDFromContext returns the authenticated user ID previously stored in the
// request context by RequireAuth.
func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	return userID, ok
}
