package helper

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestParseTokenJwt(t *testing.T) {
	const secret = "test-secret"

	access, err := GenerateToken(secret, 7, "teacher", TokenTypeAccess, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseTokenJwt(secret, access)
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if claims.CodeRole != "teacher" || claims.TokenType != TokenTypeAccess || claims.Subject != "7" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	expired, _ := GenerateToken(secret, 7, "teacher", TokenTypeAccess, -time.Minute)
	claims, err = ParseTokenJwt(secret, expired)
	if err == nil || claims == nil || claims.CodeRole != "teacher" {
		t.Fatalf("expired token should return claims + error, got %v, %+v", err, claims)
	}

	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, CustomClaims{
		CodeRole:  "admin",
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			Issuer:    Issuer,
			Audience:  jwt.ClaimStrings{Audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := ParseTokenJwt(secret, none); err == nil {
		t.Fatal("alg=none token must be rejected")
	}

	wrongAudience, _ := GenerateToken("other", 7, "teacher", TokenTypeAccess, time.Hour)
	if _, err := ParseTokenJwt(secret, wrongAudience); err == nil {
		t.Fatal("token signed with other secret must be rejected")
	}
}
