package web

import (
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/ggoulart/fashion-agent/internal/inbound/web/classic"
)

const (
	themeCookie = "tema"
	old         = "rose"
	year        = 365 * 24 * time.Hour
)

type theme = classic.Theme

var themes = []theme{{ID: "claro", Name: "Claro"}, {ID: "escuro", Name: "Escuro"}, {ID: old, Name: "Rosé"}}

func isTheme(id string) bool {
	return slices.ContainsFunc(themes, func(t theme) bool { return t.ID == id })
}

func themeOf(r *http.Request) string {
	if c, err := r.Cookie(themeCookie); err == nil && isTheme(c.Value) {
		return c.Value
	}
	return themes[0].ID
}

func (s *site) chooseTheme(w http.ResponseWriter, r *http.Request, _ string) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	id := r.PostFormValue("tema")
	if !isTheme(id) {
		s.notFound(w, r)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: themeCookie, Value: id, Path: "/", MaxAge: int(year.Seconds()), Secure: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, pageHere(r.PostFormValue("voltar")), http.StatusSeeOther)
}

// pageHere keeps the address inside this site.
func pageHere(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "" || u.Host != "" || len(u.Path) == 0 || u.Path[0] != '/' || len(u.Path) > 1 && u.Path[1] == '/' {
		return "/"
	}
	return u.String()
}
