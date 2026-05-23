package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/nebesa/backend/internal/config"
	"github.com/nebesa/backend/internal/repo"
)

type Claims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func SignAccess(cfg *config.Config, a *repo.Admin) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Email: a.Email,
		Role:  a.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   a.ID.String(),
			Issuer:    "nebesa",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWTAccessTTL)),
		},
	})
	return t.SignedString([]byte(cfg.JWTSecret))
}

func ParseBearer(r *http.Request, secret string) (*Claims, error) {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	const p = "bearer "
	if len(h) < len(p) || !strings.EqualFold(h[:len(p)], p) {
		return nil, errors.New("no bearer")
	}
	raw := strings.TrimSpace(h[len(p):])
	c, err := jwt.ParseWithClaims(raw, &Claims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	cl, ok := c.Claims.(*Claims)
	if !ok || !c.Valid || cl.Subject == "" {
		return nil, errors.New("invalid token")
	}
	return cl, nil
}

func adminID(cl *Claims) (uuid.UUID, error) {
	return uuid.Parse(cl.Subject)
}

func RequireAuth(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cl, err := ParseBearer(r, cfg.JWTSecret)
			if err != nil {
				unauth(w)
				return
			}
			id, err := adminID(cl)
			if err != nil {
				unauth(w)
				return
			}
			ctx := contextWithClaims(r, cl, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func unauth(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"success":false,"error":{"code":"UNAUTHORIZED","message":"Требуется авторизация"}}`))
}
