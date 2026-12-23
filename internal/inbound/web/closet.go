package web

import (
	"cmp"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const (
	shoes  = "Calçados"
	others = "Outros"
)

// groups are the sections of the page, in order. Any other type goes to others.
var groups = []struct {
	name  string
	types []string
}{
	{"Blusas", []string{"Blusa", "Top", "Tricô"}},
	{"Vestidos", []string{"Vestido"}},
	{"Saias e shorts", []string{"Saia", "Shorts", "Short-saia"}},
	{"Calças", []string{"Calça", "Legging"}},
	{"Agasalhos", []string{"Agasalho", "Casaco", "Jaqueta"}},
	{"Meias", []string{"Meia", "Meia-calça"}},
	{shoes, []string{"Tênis", "Bota", "Salto", "Sandália"}},
}

func groupOf(p domain.Piece) string {
	for _, g := range groups {
		if slices.ContainsFunc(g.types, func(t string) bool { return domain.SameName(t, p.Type) }) {
			return g.name
		}
	}
	return others
}

const noBrand = "Sem marca"

// dimensions are the filters. A piece passes one if it has any of the chosen
// values, and must pass them all.
var dimensions = []struct {
	key, label string
	values     func(domain.Piece) []string
}{
	{"tipo", "Tipo", func(p domain.Piece) []string { return nonEmpty(p.Type) }},
	{"cor", "Cor", func(p domain.Piece) []string { return p.Colors }},
	{"temp", "Temperatura", func(p domain.Piece) []string { return p.Weathers }},
	{"ocasiao", "Ocasião", func(p domain.Piece) []string { return p.Occasions }},
	{"marca", "Marca", func(p domain.Piece) []string { return []string{cmp.Or(p.Brand, noBrand)} }},
}

type (
	link struct {
		Label, URL string
		Current    bool
	}
	option struct {
		Value   string
		Checked bool
	}
	dimension struct {
		Key, Label string
		Options    []option
	}
	card struct {
		ID          int64
		Name, Photo string
		Shoes       bool
	}
	section struct {
		Name, URL string
		Cards     []card
	}
	menuItem struct {
		Name, Initial, URL string
		Pieces             int
		Current            bool
	}
	closetPage struct {
		Menu              []menuItem // empty if there is nothing to choose
		Title             string     // the closet's name
		Tabs              []link
		Tab, Group, Text  string
		Dimensions        []dimension
		Chosen            []link // each one goes to the page without that filter
		ClearURL, BackURL string
		Looks             bool
		Sections          []section
		Grid              bool // one section, shown whole
		Shown, Total      int
	}
)

// newClosetPage uses addresses relative to the closet's own, /name/.
func newClosetPage(name string, all []domain.Piece, q url.Values) closetPage {
	page := closetPage{Title: name, Tab: q.Get("aba"), Text: strings.TrimSpace(q.Get("busca")), Total: len(all)}
	for _, t := range []struct{ key, label string }{{"", "Tudo"}, {"roupas", "Roupas"}, {"calcados", "Calçados"}, {"looks", "Looks"}} {
		page.Tabs = append(page.Tabs, link{t.label, pageURL("aba", t.key), t.key == page.Tab})
	}
	if page.Looks = page.Tab == "looks"; page.Looks {
		return page
	}

	base := slices.DeleteFunc(slices.Clone(all), func(p domain.Piece) bool {
		isShoes := groupOf(p) == shoes
		return page.Tab == "roupas" && isShoes || page.Tab == "calcados" && !isShoes
	})
	if g := q.Get("grupo"); slices.ContainsFunc(base, func(p domain.Piece) bool { return groupOf(p) == g }) {
		page.Group, page.BackURL = g, pageURL("aba", page.Tab)
		base = slices.DeleteFunc(base, func(p domain.Piece) bool { return groupOf(p) != g })
	}

	found := domain.Filter{Text: page.Text}.Apply(base)
	if id, err := strconv.ParseInt(strings.TrimPrefix(page.Text, "#"), 10, 64); err == nil {
		found = slices.DeleteFunc(slices.Clone(base), func(p domain.Piece) bool { return p.ID != id })
	}
	for _, d := range dimensions {
		view := dimension{Key: d.key, Label: d.label}
		var names []string
		for _, p := range base {
			names = append(names, d.values(p)...)
		}
		slices.SortFunc(names, domain.CompareNames)
		chosen := []string{}
		for _, name := range slices.Compact(names) {
			on := slices.Contains(q[d.key], name)
			view.Options = append(view.Options, option{name, on})
			if on {
				chosen = append(chosen, name)
				page.Chosen = append(page.Chosen, link{Label: name, URL: without(q, d.key, name)})
			}
		}
		if len(view.Options) > 1 || len(chosen) > 0 {
			page.Dimensions = append(page.Dimensions, view)
		}
		if len(chosen) > 0 {
			found = slices.DeleteFunc(found, func(p domain.Piece) bool {
				return !slices.ContainsFunc(d.values(p), func(v string) bool { return slices.Contains(chosen, v) })
			})
		}
	}
	page.ClearURL = pageURL("aba", page.Tab, "grupo", page.Group)

	// Pieces with the shop's photo come first, as in a shop window.
	slices.SortStableFunc(found, func(a, b domain.Piece) int {
		return cmp.Or(btoi(b.Official)-btoi(a.Official), cmp.Compare(a.ID, b.ID))
	})
	page.Shown = len(found)

	if page.Group != "" || page.Text != "" || len(page.Chosen) > 0 {
		page.Grid = true
		if len(found) > 0 {
			page.Sections = []section{{Name: cmp.Or(page.Group, "Resultado"), Cards: cards(found)}}
		}
		return page
	}
	names := []string{}
	for _, g := range groups {
		names = append(names, g.name)
	}
	for _, name := range append(names, others) {
		in := slices.DeleteFunc(slices.Clone(found), func(p domain.Piece) bool { return groupOf(p) != name })
		if len(in) > 0 {
			page.Sections = append(page.Sections, section{name, pageURL("aba", page.Tab, "grupo", name), cards(in)})
		}
	}
	page.Grid = len(page.Sections) == 1
	return page
}

func newMenu(all []domain.Info, current int64) []menuItem {
	if len(all) < 2 {
		return nil
	}
	var out []menuItem
	for _, c := range all {
		// The menu's title already says "Closets".
		name := cmp.Or(strings.TrimPrefix(c.Name, "Closet "), c.Name)
		first, _ := utf8.DecodeRuneInString(name)
		out = append(out, menuItem{name, strings.ToUpper(string(first)), "/" + c.Slug + "/", c.Pieces, c.ID == current})
	}
	return out
}

func cards(ps []domain.Piece) []card {
	var out []card
	for _, p := range ps {
		c := card{ID: p.ID, Name: p.Name, Shoes: groupOf(p) == shoes}
		if len(p.Photos) > 0 {
			c.Photo = photoURL(p.Photos[0])
		}
		out = append(out, c)
	}
	return out
}

func photoURL(id string) string { return "fotos/" + id + ".jpg" }

// pageURL is the closet page with these parameters, leaving out the empty ones.
func pageURL(params ...string) string {
	q := url.Values{}
	for i := 0; i < len(params); i += 2 {
		if params[i+1] != "" {
			q.Set(params[i], params[i+1])
		}
	}
	return toURL(q)
}

func without(q url.Values, key, value string) string {
	out := url.Values{}
	for k, vs := range q {
		for _, v := range vs {
			if v != "" && (k != key || v != value) {
				out.Add(k, v)
			}
		}
	}
	return toURL(out)
}

func toURL(q url.Values) string {
	if len(q) == 0 {
		return "./"
	}
	return "./?" + q.Encode()
}

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
