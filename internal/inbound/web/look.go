package web

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const tiles = 4

type (
	lookCard struct {
		URL         string
		Name, About string
		Cover       []card
	}
	lookPage struct {
		Menu                    menu
		Title                   string
		Look                    domain.Outfit
		Occasions, GoodTo, Used string
		Cover, Pieces           []card
		Missing                 int
	}
)

func (page *closetPage) showLooks(all []domain.Outfit, occasion string) {
	names := occasionsOf(all)
	if !slices.Contains(names, occasion) {
		occasion = ""
	}
	if len(names) > 0 {
		page.LookFilters = []link{{"Todos", pageURL("aba", looks), occasion == ""}}
	}
	for _, name := range names {
		page.LookFilters = append(page.LookFilters, link{name, pageURL("aba", looks, "ocasiao", name), name == occasion})
	}
	for _, o := range all {
		if occasion == "" || slices.Contains(o.Occasions, occasion) {
			page.LookCards = append(page.LookCards, newLookCard(o, ""))
		}
	}
}

func occasionsOf(all []domain.Outfit) []string {
	var out []string
	for _, o := range all {
		out = append(out, o.Occasions...)
	}
	slices.SortFunc(out, domain.CompareNames)
	return slices.Compact(out)
}

func aboutLook(o domain.Outfit) string {
	if len(o.Missing) > 0 {
		return missingText(len(o.Missing))
	}
	return cmp.Or(goodTo(o), strings.Join(o.Occasions, ", "))
}

func goodTo(o domain.Outfit) string {
	if !o.Known {
		return ""
	}
	return fmt.Sprintf("até %d °C", o.GoodTo)
}

func missingText(n int) string {
	if n == 1 {
		return "falta uma peça"
	}
	return fmt.Sprintf("faltam %d peças", n)
}

func firstTiles(all []card) []card { return all[:min(tiles, len(all))] }

func newLookPage(o domain.Outfit) lookPage {
	pieces := cardsFrom("../", o.Worn)
	return lookPage{Title: o.Name, Look: o, Occasions: strings.Join(o.Occasions, ", "), GoodTo: goodTo(o), Used: usedText("Usado", o.Usage),
		Cover: firstTiles(pieces), Pieces: pieces, Missing: len(o.Missing)}
}

func looksWith(all []domain.Outfit, piece int64) []lookCard {
	var out []lookCard
	for _, o := range all {
		if slices.Contains(o.Pieces, piece) {
			out = append(out, newLookCard(o, "../"))
		}
	}
	return out
}

func newLookCard(o domain.Outfit, root string) lookCard {
	return lookCard{fmt.Sprintf("%slooks/%d", root, o.ID), o.Name, aboutLook(o), firstTiles(cardsFrom(root, o.Worn))}
}

func cardsFrom(root string, ps []domain.Piece) []card {
	out := cards(ps)
	for i, c := range out {
		if c.Photo != "" {
			out[i].Photo = root + c.Photo
		}
	}
	return out
}

func usedText(verb string, u domain.Usage) string {
	last, err := time.Parse(time.DateOnly, u.Last)
	if err != nil {
		return ""
	}
	day := last.Format("02/01/2006")
	if u.Days == 1 {
		return verb + " 1 vez, em " + day
	}
	return fmt.Sprintf("%s %d vezes, a última em %s", verb, u.Days, day)
}
