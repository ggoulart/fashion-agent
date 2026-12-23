// Package web is the closet's site: read-only pages rendered here, for the home
// network. Changes are made through the agent.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

//go:embed static templates
var files embed.FS

type site struct {
	closets *domain.Closets
	log     *slog.Logger
	pages   map[string]*template.Template
}

// NewHandler serves the whole site: a list of closets, and each one under its
// own address. It has no login: whoever reaches it can see every piece.
func NewHandler(closets *domain.Closets, log *slog.Logger) (http.Handler, error) {
	s := &site{closets: closets, log: log, pages: map[string]*template.Template{}}
	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}
	// Proxies and browsers keep these files for long, so a new version of one
	// needs a new address.
	asset := func(name string) (string, error) {
		b, err := fs.ReadFile(static, name)
		sum := sha256.Sum256(b)
		return "/static/" + name + "?v=" + hex.EncodeToString(sum[:6]), err
	}
	for _, page := range []string{"closets", "closet", "piece", "error"} {
		t, err := template.New("").Funcs(template.FuncMap{"asset": asset}).ParseFS(files, "templates/layout.html", "templates/"+page+".html")
		if err != nil {
			return nil, err
		}
		s.pages[page] = t
	}

	// The pages have a router of their own because "/{closet}/" also matches
	// "/static/", which the router refuses as ambiguous.
	pages := http.NewServeMux()
	pages.HandleFunc("GET /{$}", s.showClosets)
	pages.HandleFunc("GET /{closet}/{$}", s.in(s.showCloset))
	pages.HandleFunc("GET /{closet}/pecas/{id}", s.in(s.showPiece))
	pages.HandleFunc("GET /{closet}/fotos/{file}", s.in(s.showPhoto))
	pages.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) { s.notFound(w) })

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.Handle("GET /", pages)
	return secure(mux), nil
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'; script-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type closetsPage struct {
	Title   string
	Closets []domain.Info
}

// lastCloset is the cookie with the address of the closet this browser last
// opened. It only saves a tap: it gives access to nothing.
const lastCloset = "closet"

// showClosets goes straight to the last closet opened, or lists them all if
// there is none or the address is /?lista.
func (s *site) showClosets(w http.ResponseWriter, r *http.Request) {
	all, err := s.closets.List(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	last, _ := r.Cookie(lastCloset)
	for _, c := range all {
		if len(all) == 1 || last != nil && last.Value == c.Slug && !r.URL.Query().Has("lista") {
			w.Header().Set("Cache-Control", "no-cache") // the answer changes
			http.Redirect(w, r, "/"+c.Slug+"/", http.StatusFound)
			return
		}
	}
	s.render(w, http.StatusOK, "closets", closetsPage{"Closets", all})
}

// in opens the closet named in the address for the page.
func (s *site) in(show func(http.ResponseWriter, *http.Request, *domain.Closet)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := s.closets.At(r.Context(), r.PathValue("closet"))
		if errors.Is(err, domain.ErrNoCloset) {
			s.notFound(w)
			return
		} else if err != nil {
			s.fail(w, err)
			return
		}
		show(w, r, c)
	}
}

func (s *site) showCloset(w http.ResponseWriter, r *http.Request, c *domain.Closet) {
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, err)
		return
	}
	closets, err := s.closets.List(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: lastCloset, Value: c.Slug, Path: "/", MaxAge: 365 * 24 * 60 * 60, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	page := newClosetPage(c.Name, all, r.URL.Query())
	page.Menu = newMenu(closets, c.ID)
	s.render(w, http.StatusOK, "closet", page)
}

func (s *site) showPiece(w http.ResponseWriter, r *http.Request, c *domain.Closet) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w)
		return
	}
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, err)
		return
	}
	for _, p := range all {
		if p.ID == id {
			s.render(w, http.StatusOK, "piece", newPiecePage(p))
			return
		}
	}
	s.notFound(w)
}

var photoFile = regexp.MustCompile(`^([0-9a-f]{32})\.jpg$`)

func (s *site) showPhoto(w http.ResponseWriter, r *http.Request, c *domain.Closet) {
	m := photoFile.FindStringSubmatch(r.PathValue("file"))
	if m == nil {
		s.notFound(w)
		return
	}
	b, err := c.Photo(m[1])
	if errors.Is(err, domain.ErrPhotoNotFound) {
		s.notFound(w)
		return
	} else if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	// A photo never changes: another picture gets another ID.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Write(b)
}

type errorPage struct{ Title, Message string }

func (s *site) notFound(w http.ResponseWriter) {
	s.render(w, http.StatusNotFound, "error", errorPage{"Não encontrada", "Essa página ou peça não existe, ou foi removida."})
}

func (s *site) fail(w http.ResponseWriter, err error) {
	s.log.Error("site", "err", err)
	s.render(w, http.StatusInternalServerError, "error", errorPage{"Erro", "Não foi possível abrir o closet agora. Tente de novo."})
}

func (s *site) render(w http.ResponseWriter, status int, page string, data any) {
	var b bytes.Buffer // so that a failure halfway doesn't send half a page
	if err := s.pages[page].ExecuteTemplate(&b, "layout", data); err != nil {
		s.log.Error("render", "page", page, "err", err)
		http.Error(w, "erro ao montar a página", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	w.Write(b.Bytes())
}
