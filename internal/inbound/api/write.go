package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
)

const maxBody = 256 << 10

var (
	errBadRequest = domain.UserError("não deu para entender o pedido: recarregue a página e tente de novo")
	errOnlyNames  = domain.UserError("aqui dá para criar só marca e cor")
)

type (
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

func (s *server) add(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
	e, err := readEdit(w, r)
	if err != nil {
		return nil, err
	}
	return done(v.Add(r.Context(), v.who, domain.Piece{}.With(e)))
}

func (s *server) change(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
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

func (s *server) remove(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	id, err := number(r, domain.ErrPieceNotFound)
	if err != nil {
		return nil, err
	}
	return done(v.Remove(r.Context(), v.who, id))
}

func (s *server) undo(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	id, err := number(r, domain.ErrChangeNotFound)
	if err != nil {
		return nil, err
	}
	return done(v.Undo(r.Context(), v.who, id))
}

func (s *server) createCategory(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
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

func (s *server) savePhoto(v visit, w http.ResponseWriter, r *http.Request) (any, error) {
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
