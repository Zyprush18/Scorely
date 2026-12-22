package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

func unauthorized(w http.ResponseWriter, message string) {
	w.WriteHeader(helper.Unauthorized)
	json.NewEncoder(w).Encode(helper.Messages{
		Message: message,
		Errors:  "Unauthorized",
	})
}

func isBlacklisted(rdb *redis.Client, r *http.Request, tokenID string) bool {
	if tokenID == "" {
		return false
	}
	blacklisted, err := rdb.Exists(r.Context(), "blacklist_token:"+tokenID).Result()
	return err == nil && blacklisted > 0
}

func normalizeRole(codeRole string) string {
	switch strings.ToLower(strings.TrimSpace(codeRole)) {
	case "adm", "admin", "administrator":
		return "admin"
	case "tch", "teacher":
		return "teacher"
	case "sdn", "student":
		return "student"
	default:
		return strings.ToLower(strings.TrimSpace(codeRole))
	}
}

func withAuthContext(r *http.Request, subject, codeRole, tokenID string) (*http.Request, error) {
	id, err := strconv.Atoi(subject)
	if err != nil {
		return nil, err
	}
	ctx := context.WithValue(r.Context(), helper.KeyUserID, id)
	ctx = context.WithValue(ctx, helper.KeyCodeRole, normalizeRole(codeRole))
	ctx = context.WithValue(ctx, helper.KeyTokenID, tokenID)
	return r.WithContext(ctx), nil
}

func MiddlewareAuth(rdb *redis.Client, next http.Handler, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth := strings.Split(r.Header.Get("Authorization"), " ")

		if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || strings.TrimSpace(auth[1]) == "" {
			unauthorized(w, "Token Is Missing")
			return
		}

		token, err := helper.ParseTokenJwt(os.Getenv("JWT_SECRET_KEY"), strings.TrimSpace(auth[1]))
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) && token != nil && token.TokenType == helper.TokenTypeAccess {
				refreshToken, rerr := rdb.Get(r.Context(), "refresh_token:"+token.Subject).Result()
				if rerr != nil {
					unauthorized(w, "Token Is Expired")
					return
				}

				refreshClaims, rerr := helper.ParseTokenJwt(os.Getenv("REFRESH_SECRET_KEY"), refreshToken)
				if rerr != nil || refreshClaims.TokenType != helper.TokenTypeRefresh || refreshClaims.Subject != token.Subject {
					unauthorized(w, "Token Is Expired")
					return
				}

				if isBlacklisted(rdb, r, refreshClaims.ID) {
					unauthorized(w, "Token Is Expired")
					return
				}

				if !checkRole(refreshClaims.CodeRole, roles...) {
					w.WriteHeader(helper.Forbidden)
					json.NewEncoder(w).Encode(helper.Messages{
						Message: "Your role does not have access to this endpoint.",
						Errors:  "Forbidden",
					})
					return
				}

				req, aerr := withAuthContext(r, refreshClaims.Subject, refreshClaims.CodeRole, refreshClaims.ID)
				if aerr != nil {
					unauthorized(w, "Invalid Token Subject")
					return
				}

				newRefresh, rterr := helper.GenerateToken(os.Getenv("REFRESH_SECRET_KEY"), uint(req.Context().Value(helper.KeyUserID).(int)), refreshClaims.CodeRole, helper.TokenTypeRefresh, helper.RefreshTokenTTL)
				if rterr != nil {
					w.WriteHeader(helper.InternalServError)
					json.NewEncoder(w).Encode(helper.Messages{
						Message: "Something Went Wrong",
						Errors:  "Internal Server Error",
					})
					return
				}

				newToken, terr := helper.GenerateToken(os.Getenv("JWT_SECRET_KEY"), uint(req.Context().Value(helper.KeyUserID).(int)), refreshClaims.CodeRole, helper.TokenTypeAccess, helper.AccessTokenTTL)
				if terr != nil {
					w.WriteHeader(helper.InternalServError)
					json.NewEncoder(w).Encode(helper.Messages{
						Message: "Something Went Wrong",
						Errors:  "Internal Server Error",
					})
					return
				}

				if serr := rdb.Set(r.Context(), "refresh_token:"+refreshClaims.Subject, newRefresh, helper.RefreshTokenTTL).Err(); serr != nil {
					w.WriteHeader(helper.InternalServError)
					json.NewEncoder(w).Encode(helper.Messages{
						Message: "Something Went Wrong",
						Errors:  "Internal Server Error",
					})
					return
				}
				rdb.Set(r.Context(), "blacklist_token:"+refreshClaims.ID, true, helper.RefreshTokenTTL)

				w.Header().Set("X-New-Token", newToken)
				w.Header().Set("X-New-Refresh-Token", newRefresh)
				next.ServeHTTP(w, req)
				return
			}

			w.WriteHeader(helper.Unauthorized)
			json.NewEncoder(w).Encode(helper.Messages{
				Message: "Invalid Auth Token",
				Errors:  "Unauthorized",
			})
			return
		}

		if token.TokenType != helper.TokenTypeAccess {
			unauthorized(w, "Invalid Auth Token")
			return
		}

		if isBlacklisted(rdb, r, token.ID) {
			unauthorized(w, "Token Is Expired")
			return
		}

		if !checkRole(token.CodeRole, roles...) {
			w.WriteHeader(helper.Forbidden)
			json.NewEncoder(w).Encode(helper.Messages{
				Message: "Your role does not have access to this endpoint.",
				Errors:  "Forbidden",
			})
			return
		}

		req, err := withAuthContext(r, token.Subject, token.CodeRole, token.ID)
		if err != nil {
			unauthorized(w, "Invalid Token Subject")
			return
		}

		next.ServeHTTP(w, req)
	})
}

func checkRole(coderole string, role ...string) bool {
	current := normalizeRole(coderole)
	for _, v := range role {
		if current != "" && current == normalizeRole(v) {
			return true
		}
	}

	return false
}
