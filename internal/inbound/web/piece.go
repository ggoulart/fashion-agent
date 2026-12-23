package web

import (
	"maps"
	"net/url"
	"regexp"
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

var price = regexp.MustCompile(`€\s?\d[\d.,]*`)

func newPiecePage(p domain.Piece) piecePage {
	page := piecePage{Title: p.Name, Piece: p}
	for _, id := range p.Photos {
		page.Photos = append(page.Photos, photoURL(id))
	}
	page.Tags = slices.Concat(nonEmpty(p.Type), p.Colors, p.Weathers, p.Occasions, nonEmpty(p.Brand))
	if u, err := url.Parse(p.Link); err == nil && p.Link != "" {
		page.Shop = strings.TrimPrefix(u.Hostname(), "www.")
		page.Price, page.Note = price.FindString(p.LinkText), p.LinkText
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
