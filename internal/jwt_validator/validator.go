package jwtvalidator

import (
	"errors"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type Validator struct {
	signingSecret string
}

func New(signingSecret string) *Validator {
	return &Validator{signingSecret: signingSecret}
}

func (v *Validator) UserIDFromAuthorizationHeader(authorizationHeader string) (int, error) {
	if authorizationHeader == "" {
		return 0, errors.New("missing Authorization header")
	}

	const scheme = "Bearer "
	if !strings.HasPrefix(authorizationHeader, scheme) {
		return 0, errors.New("invalid Authorization header")
	}

	tokenString := strings.TrimPrefix(authorizationHeader, scheme)
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return []byte(v.signingSecret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		return 0, err
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, err
	}

	return userID, nil
}
