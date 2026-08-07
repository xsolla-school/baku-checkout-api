package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	secret    []byte
	accessTTL time.Duration
}

func NewTokenService(secret string, accessTTL time.Duration) (*TokenService, error) {
	if secret == "" {
		return nil, errors.New("empty secret")
	}

	if accessTTL <= 0 {
		return nil, errors.New("invalid access ttl")
	}

	bytes := []byte(secret)

	tokenService := &TokenService{
		secret:    bytes,
		accessTTL: accessTTL,
	}
	return tokenService, nil
}

func (service *TokenService) CreateAccessToken(userID int) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user id")
	}

	nowTime := time.Now()
	expirationTime := nowTime.Add(service.accessTTL)

	issuedAt := jwt.NewNumericDate(nowTime)
	expiresAt := jwt.NewNumericDate(expirationTime)

	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: expiresAt,
		IssuedAt:  issuedAt,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(service.secret)
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func (service *TokenService) VerifyAccessToken(tokenString string) (int, error) {
	tokenString = strings.Trim(tokenString, " ")
	if tokenString == "" {
		return 0, errors.New("empty token")
	}

	claims := &jwt.RegisteredClaims{}

	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("invalid algorithm")
		}
		return service.secret, nil
	},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return 0, err
	}

	if !parsedToken.Valid {
		return 0, errors.New("invalid token")
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, errors.New("invalid token subject")
	}

	if userID <= 0 {
		return 0, errors.New("invalid user id")
	}

	return userID, nil
}

func (service *TokenService) CreateRefreshToken() (string, error) {
	const tokenSize = 32

	randomBytes := make([]byte, tokenSize)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}
