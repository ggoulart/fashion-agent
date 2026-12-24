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
		Menu              menu
		Title             string
		Piece             domain.Piece
		Photos            []string
		Tags              []string
		Price, Shop, Note string
		Used              string
		Warmth, Details   []detail
		Looks             []lookCard
	}
)

var layers = map[int64]string{1: "Na pele", 2: "No meio", 3: "Por fora"}

func newPiecePage(p domain.Piece, tshirtTemp int64) piecePage {
	page := piecePage{Title: p.Name, Piece: p}
	for _, id := range p.Photos {
		page.Photos = append(page.Photos, "../"+photoURL(id))
	}
	page.Tags = slices.Concat(nonEmpty(p.Type), p.Colors, p.Weathers, p.Occasions, nonEmpty(p.Brand))
	if u, err := url.Parse(p.Link); err == nil && p.Link != "" {
		page.Shop = strings.TrimPrefix(u.Hostname(), "www.")
		page.Note = p.LinkText
	}
	page.Price = priceText(p.PriceCents)
	if p.Layer > 0 {
		page.Warmth = append(page.Warmth, detail{"Posição", layers[p.Layer]})
	}
	if p.Warmth > 0 {
		page.Warmth = append(page.Warmth, detail{"Esquenta", fmt.Sprintf("%d °C", p.Warmth)})
		if tshirtTemp > 0 {
			page.Warmth = append(page.Warmth, detail{"Só com camiseta", fmt.Sprintf("até %d °C", tshirtTemp-p.Warmth)})
		}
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

func priceText(cents int64) string {
	if cents == 0 {
		return ""
	}
	return fmt.Sprintf("%d,%02d €", cents/100, cents%100)
}
