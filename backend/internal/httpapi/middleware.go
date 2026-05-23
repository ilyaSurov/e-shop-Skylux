package httpapi

import (
	"net/http"
	"slices"

	"github.com/nebesa/backend/internal/api"
	"github.com/nebesa/backend/internal/config"
)

var siteStaffRoles = []string{"superadmin", "admin", "manager"}

func isSiteStaff(role string) bool {
	return slices.Contains(siteStaffRoles, role)
}

func RequireRoles(cfg *config.Config, allowed ...string) func(http.Handler) http.Handler {
	_ = cfg
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cl := ClaimsFromContext(r.Context())
			if cl == nil {
				unauth(w)
				return
			}
			ok := false
			for _, a := range allowed {
				if cl.Role == a {
					ok = true
					break
				}
			}
			if !ok {
				api.Forbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireSiteStaff(cfg *config.Config) func(http.Handler) http.Handler {
	_ = cfg
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cl := ClaimsFromContext(r.Context())
			if cl == nil {
				unauth(w)
				return
			}
			if !isSiteStaff(cl.Role) {
				api.Forbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireSuperadmin(cfg *config.Config) func(http.Handler) http.Handler {
	return RequireRoles(cfg, "superadmin")
}

func RequireProfessional(cfg *config.Config) func(http.Handler) http.Handler {
	return RequireRoles(cfg, "professional")
}

func RequireAnyAuth(cfg *config.Config) func(http.Handler) http.Handler {
	return RequireAuth(cfg)
}
