package mcp

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/modelcontextprotocol/go-sdk/auth"
)

const accessHeader = "Cf-Access-Jwt-Assertion"

// RequireAccess only lets through requests carrying a valid Cloudflare Access
// token for this application, so nothing that reaches the port another way
// (the Docker network, a misconfigured tunnel) can skip the login.
//
// teamDomain is https://<team>.cloudflareaccess.com; aud is the application's
// AUD tag. ctx bounds the lifetime of the signing-key fetches.
func RequireAccess(ctx context.Context, teamDomain, aud string) func(http.Handler) http.Handler {
	teamDomain = strings.TrimRight(teamDomain, "/")
	ctx = oidc.ClientContext(ctx, &http.Client{Timeout: 10 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, teamDomain+"/cdn-cgi/access/certs")
	verifier := oidc.NewVerifier(teamDomain, keys, &oidc.Config{ClientID: aud})

	bearer := auth.RequireBearerToken(func(ctx context.Context, raw string, _ *http.Request) (*auth.TokenInfo, error) {
		tok, err := verifier.Verify(ctx, raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", auth.ErrInvalidToken, err)
		}
		var claims struct {
			Email string `json:"email"`
		}
		if err := tok.Claims(&claims); err != nil || claims.Email == "" {
			// Service tokens have no email; only people may use the closet.
			return nil, fmt.Errorf("%w: no email", auth.ErrInvalidToken)
		}
		return &auth.TokenInfo{
			UserID:     tok.Subject,
			Expiration: tok.Expiry,
			Extra:      map[string]any{"email": claims.Email},
		}, nil
	}, nil)

	return func(next http.Handler) http.Handler {
		checked := bearer(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only Access's own header counts, never a client's Authorization.
			r = r.Clone(r.Context())
			r.Header.Del("Authorization")
			if tok := r.Header.Get(accessHeader); tok != "" {
				r.Header.Set("Authorization", "Bearer "+tok)
			}
			checked.ServeHTTP(w, r)
		})
	}
}
