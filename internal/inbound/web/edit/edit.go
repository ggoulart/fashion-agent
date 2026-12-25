// Package edit is the form that adds and changes pieces, the same for every
// theme. Each person changes only their own closet.
package edit

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

//go:embed static
var files embed.FS

const (
	Static  = "/static/edit/"
	maxBody = 256 << 10
)

var (
	errBadRequest = domain.UserError("não deu para entender o pedido: recarregue a página e tente de novo")
	errNoLogin    = domain.UserError("o login venceu: abra o closet em outra aba para entrar, volte aqui e salve de novo")
	errOnlyNames  = domain.UserError("aqui dá para criar só marca e cor")
)

type api struct {
	closets *usecase.Closets
	who     func(*http.Request) (string, error)
	log     *slog.Logger
}

type visit struct {
	*usecase.Closet
	who string
}

func Asset(name string) (string, error) {
	b, err := files.ReadFile("static/" + name)
	sum := sha256.Sum256(b)
	return Static + name + "?v=" + hex.EncodeToString(sum[:6]), err
}

func Files() (http.Handler, error) {
	static, err := fs.Sub(files, "static")
	return http.StripPrefix(Static, http.FileServerFS(static)), err
}

func Routes(mux *http.ServeMux, closets *usecase.Closets, who func(*http.Request) (string, error), log *slog.Logger) {
	a := api{closets, who, log}
	mux.HandleFunc("POST /{closet}/pecas", a.own(a.add))
	mux.HandleFunc("PATCH /{closet}/pecas/{id}", a.own(a.change))
	mux.HandleFunc("DELETE /{closet}/pecas/{id}", a.own(a.remove))
	mux.HandleFunc("POST /{closet}/mudancas/{id}/desfazer", a.own(a.undo))
	mux.HandleFunc("POST /{closet}/categorias", a.own(a.createCategory))
	mux.HandleFunc("POST /{closet}/fotos", a.own(a.savePhoto))
}

// own answers the same for a closet of somebody else and for one that doesn't exist.
func (a api) own(do func(visit, http.ResponseWriter, *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, err := a.who(r)
		if err != nil {
			a.log.Warn("login refused", "err", err)
			reply(w, http.StatusUnauthorized, failure{errNoLogin.Error()})
			return
		}
		closet, err := a.closets.Of(r.Context(), email)
		if err == nil && closet.Slug != r.PathValue("closet") {
			err = domain.ErrNoCloset
		}
		var out any
		if err == nil {
			out, err = do(visit{closet, email}, w, r)
		}
		var known domain.UserError
		switch {
		case err == nil:
			reply(w, http.StatusOK, out)
		case errors.Is(err, domain.ErrNoCloset), errors.Is(err, domain.ErrPieceNotFound), errors.Is(err, domain.ErrChangeNotFound):
			errors.As(err, &known)
			reply(w, http.StatusNotFound, failure{known.Error()})
		case errors.Is(err, domain.ErrConflict):
			reply(w, http.StatusConflict, failure{domain.ErrConflict.Error()})
		case errors.As(err, &known):
			reply(w, http.StatusUnprocessableEntity, failure{known.Error()})
		default:
			a.log.Error("site", "err", err)
			reply(w, http.StatusInternalServerError, failure{"não foi possível salvar agora, tente de novo"})
		}
	}
}

type (
	failure struct {
		Error string `json:"error"`
	}
	saved struct {
		Piece   int64 `json:"piece"`
		Change  int64 `json:"change"`
		Removed bool  `json:"removed"`
	}
	category struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	photo struct {
		ID string `json:"id"`
	}
	fields struct {
		Name       *string           `json:"name"`
		Type       *string           `json:"type"`
		Brand      *string           `json:"brand"`
		Doubt      *string           `json:"doubt"`
		Link       *string           `json:"link"`
		LinkText   *string           `json:"linkText"`
		PriceCents *int64            `json:"priceCents"`
		Layer      *int64            `json:"layer"`
		Warmth     *int64            `json:"warmth"`
		Official   *bool             `json:"official"`
		Colors     []string          `json:"colors"`
		Weathers   []string          `json:"weathers"`
		Occasions  []string          `json:"occasions"`
		Photos     []string          `json:"photos"`
		Details    map[string]string `json:"details"`
	}
)

func (in fields) edit() (domain.Edit, error) {
	var c clean.Fields
	return domain.Edit{
		Name: clean.IfSent(in.Name, c.Text), Type: clean.IfSent(in.Type, c.Text), Brand: clean.IfSent(in.Brand, c.Text), Doubt: clean.IfSent(in.Doubt, c.Text),
		Link: clean.IfSent(in.Link, strings.TrimSpace), LinkText: clean.IfSent(in.LinkText, c.Text),
		PriceCents: in.PriceCents, Layer: in.Layer, Warmth: in.Warmth, Official: in.Official,
		Colors: c.Names(in.Colors), Weathers: c.Names(in.Weathers), Occasions: c.Names(in.Occasions),
		Photos: in.Photos, Details: c.Details(in.Details),
	}, c.Err
}

func (a api) add(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
	e, err := readEdit(w, r)
	if err != nil {
		return nil, err
	}
	return done(v.Add(r.Context(), v.who, domain.Piece{}.With(e)))
}

func (a api) change(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := number(r, domain.ErrPieceNotFound)
	if err != nil {
		return nil, err
	}
	e, err := readEdit(w, r)
	if err != nil {
		return nil, err
	}
	return done(v.Edit(r.Context(), v.who, id, e))
}

func (a api) remove(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	id, err := number(r, domain.ErrPieceNotFound)
	if err != nil {
		return nil, err
	}
	return done(v.Remove(r.Context(), v.who, id))
}

func (a api) undo(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	id, err := number(r, domain.ErrChangeNotFound)
	if err != nil {
		return nil, err
	}
	return done(v.Undo(r.Context(), v.who, id))
}

func (a api) createCategory(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
	var in category
	if err := read(w, r, &in); err != nil {
		return nil, err
	}
	kind, err := domain.ParseKind(in.Kind)
	if err != nil {
		return nil, err
	}
	if kind != domain.Brands && kind != domain.Colors {
		return nil, errOnlyNames
	}
	var c clean.Fields
	name := clean.Capitalize(c.Text(in.Name))
	if kind == domain.Brands {
		name = c.Text(in.Name)
	}
	if c.Err != nil {
		return nil, c.Err
	}
	return category{string(kind), name}, v.CreateCategory(r.Context(), domain.Category{Kind: kind, Name: name})
}

func (a api) savePhoto(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, domain.MaxPhotoBytes))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return nil, domain.ErrPhotoTooLarge
	} else if err != nil {
		return nil, errBadRequest
	}
	id := domain.NewPhotoID()
	return photo{id}, v.SavePhoto(id, raw)
}

func done(c domain.Change, err error) (any, error) {
	return saved{c.After.ID, c.ID, c.After.Removed}, err
}

func number(r *http.Request, otherwise error) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, otherwise
	}
	return id, nil
}

func readEdit(w http.ResponseWriter, r *http.Request) (domain.Edit, error) {
	var in fields
	if err := read(w, r, &in); err != nil {
		return domain.Edit{}, err
	}
	return in.edit()
}

func read(w http.ResponseWriter, r *http.Request, into any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return errBadRequest
	}
	return nil
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
