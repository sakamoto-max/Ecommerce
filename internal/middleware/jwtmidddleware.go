package middleware

import (
	"context"
	"ecommerce/internal/auth"
	"ecommerce/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
)

// type HandleFunc http.HandlerFunc

type contextKey string

var claimsKey contextKey = "claims"

func JwtMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("jwt")
		if err != nil{
			response := map[string]string{
				"message": "cookie is not present",
			}

			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)

		}

		tokenFormCookie := cookie.Value

		if tokenFormCookie == "" {
			response := map[string]string{
				"message": "token is not present in the cookie",
			}

			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)

		}else {
			claims, err := auth.ValidateToken(tokenFormCookie)

			if err != nil {
				fmt.Printf("erorr : %v\n", err)
				response := map[string]string{
					"message": "error occured",
				}

				w.Header().Set("Content-type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
			} else {
				ctx := context.WithValue(r.Context(), claimsKey, claims)

				next.ServeHTTP(w, r.WithContext(ctx))

			}
		}
	})
}

func GetUserClaims(ctx context.Context) (*models.Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(*models.Claims)
	return claims, ok
}
