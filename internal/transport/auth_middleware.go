package handlers

import (
	"context"
	"errors"
	"net/http"
)

type contextKey string

const userIDContextKey contextKey = "user_id"

func (h *Handler) parseUserIDFromRequest(r *http.Request) (int, error) {
	return h.jwtValidator.UserIDFromAuthorizationHeader(r.Header.Get("Authorization"))
}

func userIDFromContext(ctx context.Context) (int, error) {
	userID, ok := ctx.Value(userIDContextKey).(int)
	if !ok {
		return 0, errors.New("missing user id in context")
	}

	return userID, nil
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.parseUserIDFromRequest(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
