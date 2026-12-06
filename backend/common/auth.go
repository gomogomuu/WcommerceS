package common

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v4"
)

var (
	jwtSecret      []byte
	accessTokenTTL time.Duration
)

func InitAuth() error {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))

	if len(secret) < 32 {
		return fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	ttlMinutes := strings.TrimSpace(os.Getenv("ACCESS_TOKEN_TTL_MINUTES"))

	minutes := 60

	if ttlMinutes != "" {
		parsed, err := strconv.Atoi(ttlMinutes)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("ACCESS_TOKEN_TTL_MINUTES must be a positive number of minutes")
		}

		minutes = parsed
	}

	jwtSecret = []byte(secret)
	accessTokenTTL = time.Duration(minutes) * time.Minute

	return nil
}

func AccessTokenTTL() time.Duration {
	return accessTokenTTL
}

type Claims struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`

	jwt.RegisteredClaims
}

func GenerateToken(userID string, username string, role string) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signed, nil
}

func parseToken(signedToken string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(signedToken, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", token.Header["alg"])
		}

		return jwtSecret, nil
	})
	if err != nil || !token.Valid || claims.UserID == "" {
		return nil, errors.New("invalid or expired access token")
	}

	return claims, nil
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", false
	}

	prefix, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(prefix, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)

	return token, token != ""
}

func RequireAuth(r *http.Request) (*Claims, bool) {
	signedToken, ok := bearerToken(r)
	if !ok {
		return nil, false
	}

	claims, err := parseToken(signedToken)
	if err != nil {
		return nil, false
	}

	return claims, true
}

func OptionalAuth(r *http.Request) *Claims {
	claims, ok := RequireAuth(r)
	if !ok {
		return nil
	}

	return claims
}

func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func ValidateCredentials(username string, password string) string {
	usernameLength := utf8.RuneCountInString(username)

	if usernameLength < 3 {
		return "username must contain at least 3 characters"
	}

	if usernameLength > 50 {
		return "username cannot exceed 50 characters"
	}

	if strings.ContainsAny(username, " \t\r\n") {
		return "username cannot contain whitespace"
	}

	if len(password) < 8 {
		return "password must contain at least 8 characters"
	}

	if len([]byte(password)) > 72 {
		return "password cannot exceed 72 bytes"
	}

	return ""
}
