package web

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type (
	detail    struct{ Label, Value string }
	piecePage struct {
		Title             string
		Piece             domain.Piece
		Photos            []string
		Tags              []string
		Price, Shop, Note string
		Details           []detail
	}
)

func newPiecePage(p domain.Piece) piecePage {
	page := piecePage{Title: p.Name, Piece: p}
	for _, id := range p.Photos {
		page.Photos = append(page.Photos, "../"+photoURL(id))
	}
	page.Tags = slices.Concat(nonEmpty(p.Type), p.Colors, p.Weathers, p.Occasions, nonEmpty(p.Brand))
	if u, err := url.Parse(p.Link); err == nil && p.Link != "" {
		page.Shop = strings.TrimPrefix(u.Hostname(), "www.")
		page.Note = p.LinkText
	}
	if p.PriceCents > 0 {
		page.Price = fmt.Sprintf("€%d,%02d", p.PriceCents/100, p.PriceCents%100)
	}
	const first = "Material"
	labels := slices.SortedFunc(maps.Keys(p.Details), func(a, b string) int {
		if a == first || b == first {
			return btoi(b == first) - btoi(a == first)
		}
		return domain.CompareNames(a, b)
	})
	for _, l := range labels {
		page.Details = append(page.Details, detail{l, p.Details[l]})
	}
	return page
}
