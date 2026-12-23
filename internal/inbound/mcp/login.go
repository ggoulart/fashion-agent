package mcp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ggoulart/fashion-agent/internal/inbound/access"
	"github.com/modelcontextprotocol/go-sdk/auth"
)

func RequireLogin(logins access.Checker) func(http.Handler) http.Handler {
	bearer := auth.RequireBearerToken(func(ctx context.Context, raw string, _ *http.Request) (*auth.TokenInfo, error) {
		login, err := logins.Check(ctx, raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", auth.ErrInvalidToken, err)
		}
		return &auth.TokenInfo{UserID: login.Subject, Expiration: login.Expires, Extra: map[string]any{"email": login.Email}}, nil
	}, nil)

	return func(next http.Handler) http.Handler {
		checked := bearer(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only Access's own header counts, never a client's Authorization.
			r = r.Clone(r.Context())
			r.Header.Del("Authorization")
			if tok := r.Header.Get(access.Header); tok != "" {
				r.Header.Set("Authorization", "Bearer "+tok)
			}
			checked.ServeHTTP(w, r)
		})
	}
}
