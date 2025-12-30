package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
)

func AdminRoleMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// userRole := strings.ToUpper(models.UserRole)
		claims, _ := GetUserClaims(r.Context())
		
		userRole := strings.ToUpper(claims.Role)

		switch{
		case userRole == "ADMIN":
			next.ServeHTTP(w, r)
		default:
			response := map[string]string{
				"message": "u dont have access to this.",
			}
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(response)
		}
	})
}
