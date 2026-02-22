package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/elzidanecodes/Task-Management/internal/response"
)

type contextKey string

const UserIDKey contextKey = "userID"

func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
				Status:  "error",
				Message: "authorization header is required",
			})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
				Status:  "error",
				Message: "invalid authorization format",
			})
			return
		}

		tokenString := parts[1]

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			response.WriteJSON(w, http.StatusInternalServerError, response.APIResponse{
				Status:  "error",
				Message: "server misconfiguration",
			})
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// algoritma token HMAC (HS256)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode enkripsi tidak valid: %v", token.Header["alg"])
			}
			
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
				Status:  "error",
				Message: "invalid or expired token",
			})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
				Status:  "error",
				Message: "invalid token claims",
			})
			return
		}

		userID, ok := claims["sub"].(string)
		if !ok {
			response.WriteJSON(w, http.StatusUnauthorized, response.APIResponse{
				Status:  "error",
				Message: "invalid token payload",
			})
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}