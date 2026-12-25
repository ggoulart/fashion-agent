package api

import (
	"cmp"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type (
	account struct {
		Email   string    `json:"email"`
		Name    string    `json:"name"`
		Family  string    `json:"family"`
		Own     string    `json:"own"`
		Closets []summary `json:"closets"`
	}
	summary struct {
		Slug   string `json:"slug"`
		Name   string `json:"name"`
		Pieces int    `json:"pieces"`
	}
	closet struct {
		Slug      string   `json:"slug"`
		Name      string   `json:"name"`
		Own       bool     `json:"own"`
		Tshirt    int64    `json:"tshirt"`
		Groups    []group  `json:"groups"`
		Brands    []string `json:"brands"`
		Colors    []string `json:"colors"`
		Weathers  []string `json:"weathers"`
		Occasions []string `json:"occasions"`
		Pieces    []piece  `json:"pieces"`
		Looks     []look   `json:"looks"`
	}
	group struct {
		Name  string   `json:"name"`
		Tab   string   `json:"tab"`
		Types []string `json:"types"`
	}
	usage struct {
		Days int64  `json:"days"`
		Last string `json:"last"`
	}
	piece struct {
		ID         int64             `json:"id"`
		Name       string            `json:"name"`
		Type       string            `json:"type"`
		Brand      string            `json:"brand"`
		Doubt      string            `json:"doubt"`
		Link       string            `json:"link"`
		LinkText   string            `json:"linkText"`
		PriceCents int64             `json:"priceCents"`
		Layer      int64             `json:"layer"`
		Warmth     int64             `json:"warmth"`
		Official   bool              `json:"official"`
		Colors     []string          `json:"colors"`
		Weathers   []string          `json:"weathers"`
		Occasions  []string          `json:"occasions"`
		Photos     []string          `json:"photos"`
		Details    map[string]string `json:"details"`
		Usage      usage             `json:"usage"`
	}
	look struct {
		ID        int64    `json:"id"`
		Name      string   `json:"name"`
		Note      string   `json:"note"`
		Occasions []string `json:"occasions"`
		Pieces    []int64  `json:"pieces"` // only those still in the closet
		Missing   int      `json:"missing"`
		GoodTo    *int64   `json:"goodTo"` // null if unknown
		Usage     usage    `json:"usage"`
	}
)

func (s *server) account(_ http.ResponseWriter, r *http.Request, email string) (any, error) {
	own, err := s.closets.Of(r.Context(), email)
	if errors.Is(err, domain.ErrNoCloset) {
		return account{Email: email, Closets: []summary{}}, nil
	} else if err != nil {
		return nil, err
	}
	seen, err := s.closets.VisibleTo(r.Context(), email)
	if err != nil {
		return nil, err
	}
	out := account{Email: email, Name: ownerOf(own.Info), Family: own.Family, Own: own.Slug, Closets: []summary{}}
	for _, c := range seen {
		out.Closets = append(out.Closets, summary{c.Slug, ownerOf(c.Info), c.Pieces})
	}
	return out, nil
}

func ownerOf(c domain.Info) string {
	return cmp.Or(strings.TrimPrefix(c.Name, "Closet "), c.Name)
}

func (s *server) closet(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	ctx := r.Context()
	all, err := v.Search(ctx, domain.Filter{})
	if err != nil {
		return nil, err
	}
	names, err := v.Categories(ctx)
	if err != nil {
		return nil, err
	}
	groups, err := v.Groups(ctx)
	if err != nil {
		return nil, err
	}
	looks, err := v.Looks(ctx, false)
	if err != nil {
		return nil, err
	}
	used, err := v.Usages(ctx)
	if err != nil {
		return nil, err
	}
	out := closet{
		Slug: v.Slug, Name: v.Name, Own: v.own, Tshirt: v.TshirtTemp, Groups: []group{}, Pieces: []piece{}, Looks: []look{},
		Brands: list(names[domain.Brands]), Colors: list(names[domain.Colors]), Weathers: list(names[domain.Weathers]), Occasions: list(names[domain.Occasions]),
	}
	for _, g := range groups {
		out.Groups = append(out.Groups, group{g.Name, g.Tab, list(g.Types)})
	}
	for _, p := range all {
		out.Pieces = append(out.Pieces, toPiece(p, used.Pieces[p.ID]))
	}
	for _, o := range looks {
		out.Looks = append(out.Looks, toLook(o))
	}
	return out, nil
}

func toPiece(p domain.Piece, u domain.Usage) piece {
	details := p.Details
	if details == nil {
		details = map[string]string{}
	}
	return piece{
		ID: p.ID, Name: p.Name, Type: p.Type, Brand: p.Brand, Doubt: p.Doubt, Link: p.Link, LinkText: p.LinkText,
		PriceCents: p.PriceCents, Layer: p.Layer, Warmth: p.Warmth, Official: p.Official,
		Colors: list(p.Colors), Weathers: list(p.Weathers), Occasions: list(p.Occasions), Photos: list(p.Photos),
		Details: details, Usage: usage(u),
	}
}

func toLook(o domain.Outfit) look {
	out := look{ID: o.ID, Name: o.Name, Note: o.Note, Occasions: list(o.Occasions), Pieces: []int64{}, Missing: len(o.Missing), Usage: usage(o.Usage)}
	for _, p := range o.Worn {
		out.Pieces = append(out.Pieces, p.ID)
	}
	if o.Known {
		out.GoodTo = &o.GoodTo
	}
	return out
}

// list is never nil, which JSON would show as null.
func list(names []string) []string { return append([]string{}, names...) }

var photoFile = regexp.MustCompile(`^([0-9a-f]{32})\.jpg$`)

func (s *server) photo(v visit, _ http.ResponseWriter, r *http.Request) (any, error) {
	m := photoFile.FindStringSubmatch(r.PathValue("file"))
	if m == nil {
		return nil, domain.ErrPhotoNotFound
	}
	b, err := v.Photo(m[1])
	return picture(b), err
}
