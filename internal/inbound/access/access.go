// Package access checks the logins made at Cloudflare Access.
package access

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Header is set by Access itself, never by a client that got past it.
const Header = "Cf-Access-Jwt-Assertion"

var ErrNoLogin = errors.New("no valid login")

type Login struct {
	Email, Subject string
	Expires        time.Time
}

type Checker struct{ verifier *oidc.IDTokenVerifier }

// NewChecker accepts only the logins made for one Access application.
func NewChecker(ctx context.Context, teamDomain, aud string) Checker {
	teamDomain = strings.TrimRight(teamDomain, "/")
	ctx = oidc.ClientContext(ctx, &http.Client{Timeout: 10 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, teamDomain+"/cdn-cgi/access/certs")
	return Checker{oidc.NewVerifier(teamDomain, keys, &oidc.Config{ClientID: aud})}
}

func (c Checker) Check(ctx context.Context, token string) (Login, error) {
	tok, err := c.verifier.Verify(ctx, token)
	if err != nil {
		return Login{}, errors.Join(ErrNoLogin, err)
	}
	var claims struct {
		Email string `json:"email"`
	}
	// Service tokens have no email; only people may use the closet.
	if err := tok.Claims(&claims); err != nil || claims.Email == "" {
		return Login{}, errors.Join(ErrNoLogin, err, errors.New("no email"))
	}
	return Login{claims.Email, tok.Subject, tok.Expiry}, nil
}

func (c Checker) Email(r *http.Request) (string, error) {
	login, err := c.Check(r.Context(), r.Header.Get(Header))
	return login.Email, err
}
