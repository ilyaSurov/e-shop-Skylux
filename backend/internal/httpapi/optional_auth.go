package httpapi

import (
	"net/http"

	"github.com/nebesa/backend/internal/config"
)

// OptionalAuth добавляет claims в контекст, если передан валидный Bearer-токен.
func OptionalAuth(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cl, err := ParseBearer(r, cfg.JWTSecret)
			if err == nil {
				if id, err := adminID(cl); err == nil {
					r = r.WithContext(contextWithClaims(r, cl, id))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
