package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type ctxKey string

const (
	claimsKey  ctxKey = "claims"
	adminIDKey ctxKey = "adminID"
)

type ctxClaims struct {
	*Claims
	AdminID uuid.UUID
}

func contextWithClaims(r *http.Request, c *Claims, adminID uuid.UUID) context.Context {
	ctx := context.WithValue(r.Context(), claimsKey, c)
	ctx = context.WithValue(ctx, adminIDKey, adminID)
	return ctx
}

func ClaimsFromContext(ctx context.Context) *ctxClaims {
	cl, ok := ctx.Value(claimsKey).(*Claims)
	if !ok || cl == nil {
		return nil
	}
	id, _ := ctx.Value(adminIDKey).(uuid.UUID)
	return &ctxClaims{Claims: cl, AdminID: id}
}
