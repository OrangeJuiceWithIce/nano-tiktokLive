package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "liveplatform"
	audience = "liveplatform-api"
	TokenTTL = 2 * time.Hour
)

var jwtKey []byte

func InitJWT(secret string) error {

	if len(secret) < 32 {
		return errors.New("JWT secret is too short")
	}

	jwtKey = []byte(secret)

	return nil
}

func IssueToken(userID int64) (string, error) {

	if userID <= 0 || len(jwtKey) == 0 {
		return "", errors.New("invalid token configuration")
	}

	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject: strconv.FormatInt(userID, 10),

		Issuer: issuer,

		Audience: jwt.ClaimStrings{audience},

		IssuedAt: jwt.NewNumericDate(now),

		ExpiresAt: jwt.NewNumericDate(
			now.Add(TokenTTL),
		),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(jwtKey)
}

func VerifyToken(rawToken string) (int64, error) {

	if len(jwtKey) == 0 {
		return 0, errors.New("JWT is not initialized")
	}

	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,

		func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		},

		jwt.WithValidMethods([]string{"HS256"}),

		jwt.WithIssuer(issuer),

		jwt.WithAudience(audience),

		jwt.WithExpirationRequired(),
	)

	if err != nil || !token.Valid {
		return 0, errors.New("invalid token")
	}

	uid, err := strconv.ParseInt(
		claims.Subject,
		10,
		64,
	)

	if err != nil || uid <= 0 {
		return 0, errors.New("invalid user id")
	}

	return uid, nil
}
