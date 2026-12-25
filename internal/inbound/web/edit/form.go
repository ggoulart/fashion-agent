package edit

import (
	"cmp"
	"context"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type (
	// Form is all that the form needs to open. Piece is nil for a new one.
	Form struct {
		Closet    string   `json:"closet"`
		Tshirt    int64    `json:"tshirt"`
		Piece     *piece   `json:"piece"`
		Groups    []group  `json:"groups"`
		Brands    []string `json:"brands"`
		Colors    []string `json:"colors"`
		Weathers  []string `json:"weathers"`
		Occasions []string `json:"occasions"`
	}
	group struct {
		Name  string   `json:"name"`
		Tab   string   `json:"tab"`
		Types []string `json:"types"`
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
	}
)

// Open prepares the form for the piece, or for a new one when id is 0. The
// colors and occasions this closet uses most come first.
func Open(ctx context.Context, c *usecase.Closet, id int64) (Form, error) {
	all, err := c.Search(ctx, domain.Filter{})
	if err != nil {
		return Form{}, err
	}
	names, err := c.Categories(ctx)
	if err != nil {
		return Form{}, err
	}
	groups, err := c.Groups(ctx)
	if err != nil {
		return Form{}, err
	}
	brands := slices.Clone(names[domain.Brands])
	slices.SortFunc(brands, domain.CompareNames)
	form := Form{
		Closet: c.Slug, Tshirt: c.TshirtTemp, Groups: []group{}, Brands: list(brands), Weathers: fromHotToCold(names[domain.Weathers]),
		Colors:    mostUsed(names[domain.Colors], all, func(p domain.Piece) []string { return p.Colors }),
		Occasions: mostUsed(names[domain.Occasions], all, func(p domain.Piece) []string { return p.Occasions }),
	}
	for _, g := range groups {
		form.Groups = append(form.Groups, group{g.Name, g.Tab, list(g.Types)})
	}
	if id == 0 {
		return form, nil
	}
	i := slices.IndexFunc(all, func(p domain.Piece) bool { return p.ID == id })
	if i < 0 {
		return Form{}, domain.ErrPieceNotFound
	}
	p := all[i]
	form.Piece = &piece{
		ID: p.ID, Name: p.Name, Type: p.Type, Brand: p.Brand, Doubt: p.Doubt, Link: p.Link, LinkText: p.LinkText,
		PriceCents: p.PriceCents, Layer: p.Layer, Warmth: p.Warmth, Official: p.Official,
		Colors: list(p.Colors), Weathers: list(p.Weathers), Occasions: list(p.Occasions), Photos: list(p.Photos), Details: p.Details,
	}
	if p.Details == nil {
		form.Piece.Details = map[string]string{}
	}
	return form, nil
}

func fromHotToCold(names []string) []string {
	order := []string{"Calor", "Meia estação", "Frio", "Camada"}
	return slices.SortedStableFunc(slices.Values(names), func(a, b string) int {
		return cmp.Compare(slices.Index(order, a), slices.Index(order, b))
	})
}

func mostUsed(names []string, all []domain.Piece, of func(domain.Piece) []string) []string {
	used := map[string]int{}
	for _, p := range all {
		for _, n := range of(p) {
			used[n]++
		}
	}
	return slices.SortedFunc(slices.Values(names), func(a, b string) int {
		return cmp.Or(cmp.Compare(used[b], used[a]), domain.CompareNames(a, b))
	})
}

// list is never nil, which JSON would show as null.
func list(names []string) []string { return append([]string{}, names...) }
