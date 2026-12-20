package helper

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
	Issuer           = "Scorely-Auth-Service"
	Audience         = "frontend-app"
	AccessTokenTTL   = 24 * time.Hour
	RefreshTokenTTL  = 7 * 24 * time.Hour
)

type CustomClaims struct {
	CodeRole  string `json:"code_role"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateToken(secretKey string, user_id uint, code_role, tokenType string, ttl time.Duration) (string, error) {
	claims := CustomClaims{
		CodeRole:  code_role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(),
			Subject:   strconv.Itoa(int(user_id)),
			Issuer:    Issuer,
			Audience:  []string{Audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(secretKey))

	return ss, err
}

func ParseTokenJwt(secretKey, tokenJwt string) (*CustomClaims, error) {
	secret := []byte(secretKey)

	token, err := jwt.ParseWithClaims(tokenJwt, &CustomClaims{}, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(Issuer), jwt.WithAudience(Audience))

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			claims, ok := token.Claims.(*CustomClaims)
			if ok {
				return claims, err
			}
		}
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
