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
	"slices"
	"strconv"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/web/classic"
	"github.com/ggoulart/fashion-agent/internal/inbound/web/edit"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

//go:embed static templates
var files embed.FS

// Who tells the email of the person logged in.
type Who func(*http.Request) (string, error)

type site struct {
	closets *usecase.Closets
	who     Who
	log     *slog.Logger
	pages   map[string]*template.Template
}

func NewHandler(closets *usecase.Closets, who Who, log *slog.Logger) (http.Handler, error) {
	s := &site{closets: closets, who: who, log: log, pages: map[string]*template.Template{}}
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
	for _, page := range []string{"closets", "closet", "piece", "look", "form", "error"} {
		t, err := template.New("").Funcs(template.FuncMap{"asset": asset, "shared": edit.Asset}).ParseFS(files, "templates/layout.html", "templates/menu.html", "templates/cover.html", "templates/"+page+".html")
		if err != nil {
			return nil, err
		}
		s.pages[page] = t
	}

	// The pages have a router of their own because "/{closet}/" also matches
	// "/static/", which the router refuses as ambiguous.
	pages := http.NewServeMux()
	pages.HandleFunc("GET /{$}", s.loggedIn(s.showClosets))
	pages.HandleFunc("GET /{closet}/{$}", s.in(s.showCloset))
	pages.HandleFunc("GET /{closet}/pecas/{id}", s.in(s.showPiece))
	pages.HandleFunc("GET /{closet}/pecas/nova", s.in(s.showForm))
	pages.HandleFunc("GET /{closet}/pecas/{id}/editar", s.in(s.showForm))
	pages.HandleFunc("GET /{closet}/looks/{id}", s.in(s.showLook))
	pages.HandleFunc("GET /{closet}/fotos/{file}", s.in(s.showPhoto))
	pages.HandleFunc("GET /", s.loggedIn(func(w http.ResponseWriter, r *http.Request, _ string) { s.notFound(w, r) }))

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	before, err := classic.NewHandler(closets, classic.Who(who), log, themes)
	if err != nil {
		return nil, err
	}
	mux.Handle("GET "+classic.Static, before)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if themeOf(r) == old {
			before.ServeHTTP(w, r)
			return
		}
		pages.ServeHTTP(w, r)
	})
	mux.HandleFunc("POST /tema", s.loggedIn(s.chooseTheme))
	shared, err := edit.Files()
	if err != nil {
		return nil, err
	}
	mux.Handle("GET "+edit.Static, shared)
	edit.Routes(mux, closets, who, log)
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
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

type closetsPage struct {
	Title   string
	Closets []domain.Summary
}

func (s *site) loggedIn(show func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, err := s.who(r)
		if err != nil {
			s.log.Warn("login refused", "err", err)
			s.render(w, r, http.StatusUnauthorized, "error", errorPage{"Entre de novo", "Não foi possível confirmar o seu login. Feche esta página e abra o closet outra vez."})
			return
		}
		show(w, r, email)
	}
}

func (s *site) showClosets(w http.ResponseWriter, r *http.Request, email string) {
	own, err := s.closets.Of(r.Context(), email)
	if errors.Is(err, domain.ErrNoCloset) {
		s.render(w, r, http.StatusForbidden, "error", errorPage{"Sem closet", "Você entrou como " + email + ", mas esta conta ainda não tem um closet."})
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	if !r.URL.Query().Has("lista") {
		w.Header().Set("Cache-Control", "no-cache")
		http.Redirect(w, r, "/"+own.Slug+"/", http.StatusFound)
		return
	}
	visible, err := s.closets.VisibleTo(r.Context(), email)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "closets", closetsPage{"Closets", visible})
}

type visit struct {
	*usecase.Closet
	own     domain.Info
	visible []domain.Summary
}

// in answers the same for a closet that the person may not see and for one that
// doesn't exist.
func (s *site) in(show func(http.ResponseWriter, *http.Request, visit)) http.HandlerFunc {
	return s.loggedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		own, err := s.closets.Of(r.Context(), email)
		if errors.Is(err, domain.ErrNoCloset) {
			s.notFound(w, r)
			return
		} else if err != nil {
			s.fail(w, r, err)
			return
		}
		visible, err := s.closets.VisibleTo(r.Context(), email)
		if err == nil && !slices.ContainsFunc(visible, func(c domain.Summary) bool { return c.Slug == r.PathValue("closet") }) {
			err = domain.ErrNoCloset
		}
		if errors.Is(err, domain.ErrNoCloset) {
			s.notFound(w, r)
			return
		} else if err != nil {
			s.fail(w, r, err)
			return
		}
		c, err := s.closets.At(r.Context(), r.PathValue("closet"))
		if err != nil {
			s.fail(w, r, err)
			return
		}
		show(w, r, visit{c, own.Info, visible})
	})
}

func (s *site) showCloset(w http.ResponseWriter, r *http.Request, c visit) {
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	groups, err := c.Groups(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page := newClosetPage(c.Name, all, groups, r.URL.Query())
	page.Menu = newMenu(c.own, c.Info, c.visible, all, groups, page.Here).at(r)
	if page.Looks || page.Home != nil {
		saved, err := c.Looks(r.Context(), false)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if page.Home != nil {
			page.Home.showLook(saved)
		} else {
			page.showLooks(saved, r.URL.Query().Get("ocasiao"))
		}
	}
	s.render(w, r, http.StatusOK, "closet", page)
}

func (s *site) showPiece(w http.ResponseWriter, r *http.Request, c visit) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, p := range all {
		if p.ID == id {
			groups, err := c.Groups(r.Context())
			if err != nil {
				s.fail(w, r, err)
				return
			}
			saved, err := c.Looks(r.Context(), false)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			page := newPiecePage(p, c.TshirtTemp)
			page.Looks = looksWith(saved, p.ID)
			used, err := c.Usages(r.Context())
			if err != nil {
				s.fail(w, r, err)
				return
			}
			page.Used = usedText("Usada", used.Pieces[p.ID])
			page.Menu = newMenu(c.own, c.Info, c.visible, all, groups, "").at(r)
			s.render(w, r, http.StatusOK, "piece", page)
			return
		}
	}
	s.notFound(w, r)
}

type formPage struct {
	Menu  menu
	Title string
	Form  edit.Form
}

func (s *site) showForm(w http.ResponseWriter, r *http.Request, c visit) {
	var id int64
	page := formPage{Title: "Nova peça"}
	if sent := r.PathValue("id"); sent != "" {
		var err error
		if id, err = strconv.ParseInt(sent, 10, 64); err != nil || id < 1 {
			s.notFound(w, r)
			return
		}
		page.Title = "Editar peça"
	}
	if c.own.ID != c.ID {
		s.notFound(w, r)
		return
	}
	form, err := edit.Open(r.Context(), c.Closet, id)
	if errors.Is(err, domain.ErrPieceNotFound) {
		s.notFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	page.Form = form
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	groups, err := c.Groups(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page.Menu = newMenu(c.own, c.Info, c.visible, all, groups, "").at(r)
	s.render(w, r, http.StatusOK, "form", page)
}

func (s *site) showLook(w http.ResponseWriter, r *http.Request, c visit) {
	saved, err := c.Looks(r.Context(), false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	i := slices.IndexFunc(saved, func(o domain.Outfit) bool { return strconv.FormatInt(o.ID, 10) == r.PathValue("id") })
	if i < 0 {
		s.notFound(w, r)
		return
	}
	all, err := c.Search(r.Context(), domain.Filter{})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	groups, err := c.Groups(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page := newLookPage(saved[i])
	page.Menu = newMenu(c.own, c.Info, c.visible, all, groups, "").at(r)
	s.render(w, r, http.StatusOK, "look", page)
}

var photoFile = regexp.MustCompile(`^([0-9a-f]{32})\.jpg$`)

func (s *site) showPhoto(w http.ResponseWriter, r *http.Request, c visit) {
	m := photoFile.FindStringSubmatch(r.PathValue("file"))
	if m == nil {
		s.notFound(w, r)
		return
	}
	b, err := c.Photo(m[1])
	if errors.Is(err, domain.ErrPhotoNotFound) {
		s.notFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Write(b)
}

type errorPage struct{ Title, Message string }

func (s *site) notFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusNotFound, "error", errorPage{"Não encontrada", "Essa página ou peça não existe, ou foi removida."})
}

func (s *site) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("site", "err", err)
	s.render(w, r, http.StatusInternalServerError, "error", errorPage{"Erro", "Não foi possível abrir o closet agora. Tente de novo."})
}

type layout struct {
	Theme string
	Page  any
}

func (s *site) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	var b bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&b, "layout", layout{themeOf(r), data}); err != nil {
		s.log.Error("render", "page", page, "err", err)
		http.Error(w, "erro ao montar a página", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	w.Write(b.Bytes())
}
