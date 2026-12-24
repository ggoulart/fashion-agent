package web

import (
	"cmp"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const latest = 10

type (
	shelf struct {
		Name, URL, Photo string
		Pieces           int
	}
	homePage struct {
		Look    *lookCard
		Shelves []shelf
		News    []card
	}
)

func newHomePage(all []domain.Piece, groups []domain.Group, types catalog) *homePage {
	home := homePage{}
	recent := slices.SortedFunc(slices.Values(all), func(a, b domain.Piece) int { return cmp.Compare(b.ID, a.ID) })
	for _, g := range append(slices.Clone(groups), types.group(domain.Piece{})) {
		if in := keep(recent, func(p domain.Piece) bool { return types.group(p).Name == g.Name }); len(in) > 0 {
			home.Shelves = append(home.Shelves, shelf{g.Name, pageURL("aba", g.Tab, "grupo", g.Name), bestPhoto(in), len(in)})
		}
	}
	home.News = cards(recent[:min(latest, len(recent))])
	return &home
}

func bestPhoto(ps []domain.Piece) string {
	pictured := keep(ps, func(p domain.Piece) bool { return len(p.Photos) > 0 })
	if len(pictured) == 0 {
		return ""
	}
	i := max(0, slices.IndexFunc(pictured, func(p domain.Piece) bool { return p.Official }))
	return photoURL(pictured[i].Photos[0])
}

func (home *homePage) showLook(all []domain.Outfit) {
	whole := slices.DeleteFunc(slices.Clone(all), func(o domain.Outfit) bool { return len(o.Missing) > 0 })
	if len(whole) == 0 {
		return
	}
	newest := slices.MaxFunc(whole, func(a, b domain.Outfit) int { return cmp.Compare(a.ID, b.ID) })
	look := newLookCard(newest, "")
	home.Look = &look
}
