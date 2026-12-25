// Package api serves the site: its built files, and the JSON they read and
// write. A person reads the closets of the family and changes only their own.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

const (
	themeCookie  = "theme"
	defaultTheme = "rose"
)

var (
	themes = []string{"light", "dark", defaultTheme}

	errNoLogin = domain.UserError("não foi possível confirmar o seu login: recarregue a página para entrar de novo")
)

// Who tells the email of the person logged in.
type Who func(*http.Request) (string, error)

type server struct {
	closets *usecase.Closets
	who     Who
	log     *slog.Logger
}

type visit struct {
	*usecase.Closet
	who string
	own bool
}

func NewHandler(closets *usecase.Closets, who Who, site fs.FS, log *slog.Logger) (http.Handler, error) {
	index, err := fs.ReadFile(site, "index.html")
	if err != nil {
		return nil, fmt.Errorf("the site is not built, run npm run build in web: %w", err)
	}
	s := &server{closets, who, log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusNotFound, failure{"esse endereço não existe"})
	})
	mux.HandleFunc("GET /api/account", s.loggedIn(s.account))
	mux.HandleFunc("GET /api/closets/{closet}", s.visible(s.closet))
	mux.HandleFunc("GET /api/closets/{closet}/photos/{file}", s.visible(s.photo))
	mux.HandleFunc("POST /api/closets/{closet}/photos", s.own(s.savePhoto))
	mux.HandleFunc("POST /api/closets/{closet}/pieces", s.own(s.add))
	mux.HandleFunc("PATCH /api/closets/{closet}/pieces/{id}", s.own(s.change))
	mux.HandleFunc("DELETE /api/closets/{closet}/pieces/{id}", s.own(s.remove))
	mux.HandleFunc("POST /api/closets/{closet}/changes/{id}/undo", s.own(s.undo))
	mux.HandleFunc("POST /api/closets/{closet}/categories", s.own(s.createCategory))
	files := http.FileServerFS(site)
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		// The build puts a hash of the content in the names.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /", showSite(index))
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

// showSite sends the same page for every address: the site itself reads the
// address. Only the theme goes in here, so that the first paint has its colors.
func showSite(index []byte) http.HandlerFunc {
	pages := map[string][]byte{}
	for _, theme := range themes {
		pages[theme] = bytes.Replace(index, []byte(`data-theme="`+defaultTheme+`"`), []byte(`data-theme="`+theme+`"`), 1)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		theme := defaultTheme
		if c, err := r.Cookie(themeCookie); err == nil && slices.Contains(themes, c.Value) {
			theme = c.Value
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(pages[theme])
	}
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'; script-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type answer func(w http.ResponseWriter, r *http.Request, email string) (any, error)

func (s *server) loggedIn(do answer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, err := s.who(r)
		if err != nil {
			s.log.Warn("login refused", "err", err)
			reply(w, http.StatusUnauthorized, failure{errNoLogin.Error()})
			return
		}
		out, err := do(w, r, email)
		if err != nil {
			s.refuse(w, err)
			return
		}
		if jpeg, ok := out.(picture); ok {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
			w.Write(jpeg)
			return
		}
		reply(w, http.StatusOK, out)
	}
}

type picture []byte

type action func(v visit, w http.ResponseWriter, r *http.Request) (any, error)

// visible answers the same for a closet that the person may not see and for
// one that doesn't exist.
func (s *server) visible(do action) http.HandlerFunc {
	return s.loggedIn(func(w http.ResponseWriter, r *http.Request, email string) (any, error) {
		v, err := s.visit(r, email)
		if err != nil {
			return nil, err
		}
		return do(v, w, r)
	})
}

func (s *server) own(do action) http.HandlerFunc {
	return s.visible(func(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
		if !v.own {
			return nil, domain.ErrNoCloset
		}
		return do(v, w, r)
	})
}

func (s *server) visit(r *http.Request, email string) (visit, error) {
	own, err := s.closets.Of(r.Context(), email)
	if err != nil {
		return visit{}, err
	}
	slug := r.PathValue("closet")
	if own.Slug == slug {
		return visit{own, email, true}, nil
	}
	seen, err := s.closets.VisibleTo(r.Context(), email)
	if err != nil {
		return visit{}, err
	}
	if !slices.ContainsFunc(seen, func(c domain.Summary) bool { return c.Slug == slug }) {
		return visit{}, domain.ErrNoCloset
	}
	other, err := s.closets.At(r.Context(), slug)
	return visit{other, email, false}, err
}

type failure struct {
	Error string `json:"error"`
}

func (s *server) refuse(w http.ResponseWriter, err error) {
	var known domain.UserError
	if !errors.As(err, &known) {
		s.log.Error("site", "err", err)
		reply(w, http.StatusInternalServerError, failure{"não foi possível abrir o closet agora, tente de novo"})
		return
	}
	status := http.StatusUnprocessableEntity
	switch known {
	case domain.ErrNoCloset, domain.ErrPieceNotFound, domain.ErrChangeNotFound, domain.ErrPhotoNotFound:
		status = http.StatusNotFound
	case domain.ErrConflict:
		status = http.StatusConflict
	}
	reply(w, status, failure{known.Error()})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
