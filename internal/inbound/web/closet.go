package web

import (
	"cmp"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const (
	looks = "Looks"
)

type catalog map[string]domain.Group

func newCatalog(groups []domain.Group) catalog {
	c := catalog{}
	for _, g := range groups {
		for _, t := range g.Types {
			c[t] = g
		}
	}
	return c
}

func (c catalog) group(p domain.Piece) domain.Group {
	if g, ok := c[p.Type]; ok {
		return g
	}
	return domain.Group{Name: "Outros"}
}

const noBrand = "Sem marca"

var dimensions = []struct {
	key, label string
	values     func(domain.Piece) []string
}{
	{"tipo", "Categoria", func(p domain.Piece) []string { return nonEmpty(p.Type) }},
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
		Chosen     int
	}
	card struct {
		ID          int64
		Name, Photo string
		Brand       string
		Price       string
		Doubt       string
	}
	closetPage struct {
		Menu             menu
		Title            string
		Tabs, Groups     []link
		Heading          string
		Tab, Group, Text string
		View             string
		Dimensions       []dimension
		Chosen           []link
		ClearURL         string
		Looks            bool
		LookFilters      []link
		LookCards        []lookCard
		Cards            []card
		Home             *homePage
		Shown, Total     int
		Here             string
	}
)

func newClosetPage(name string, all []domain.Piece, groups []domain.Group, q url.Values) closetPage {
	types := newCatalog(groups)
	page := closetPage{Title: name, Text: strings.TrimSpace(q.Get("busca")), Total: len(all)}
	if view := q.Get("ver"); views[view] != "" {
		page.View = view
	}
	page.setTabs(tabsOf(all, groups, types), q.Get("aba"))
	page.Here = pageURL("aba", page.Tab, "ver", page.View)
	if page.Looks = page.Tab == looks; page.Looks {
		return page
	}

	base := keep(all, func(p domain.Piece) bool { return page.Tab == "" || types.group(p).Tab == page.Tab })
	page.setGroups(base, groups, types, q.Get("grupo"))
	if page.View == toCheck {
		base = keep(base, inDoubt)
	}
	if g := q.Get("grupo"); page.View == "" && slices.ContainsFunc(base, func(p domain.Piece) bool { return types.group(p).Name == g }) {
		page.Group = g
		base = keep(base, func(p domain.Piece) bool { return types.group(p).Name == g })
	}

	found := domain.Filter{Text: page.Text}.Apply(base)
	if id, err := strconv.ParseInt(strings.TrimPrefix(page.Text, "#"), 10, 64); err == nil {
		found = keep(base, func(p domain.Piece) bool { return p.ID == id })
	}
	for _, d := range dimensions {
		var chosen []string
		options := optionsOf(base, d.values, q[d.key])
		for _, o := range options {
			if o.Checked {
				chosen = append(chosen, o.Value)
				page.Chosen = append(page.Chosen, link{Label: o.Value, URL: without(q, d.key, o.Value)})
			}
		}
		if len(options) > 1 || len(chosen) > 0 {
			page.Dimensions = append(page.Dimensions, dimension{d.key, d.label, options, len(chosen)})
		}
		if len(chosen) > 0 {
			found = keep(found, func(p domain.Piece) bool {
				return slices.ContainsFunc(d.values(p), func(v string) bool { return slices.Contains(chosen, v) })
			})
		}
	}
	page.ClearURL = pageURL("aba", page.Tab, "grupo", page.Group, "ver", page.View)

	if len(all) > 0 && page.Tab == "" && page.View == "" && page.Group == "" && page.Text == "" && len(page.Chosen) == 0 {
		page.Home = newHomePage(all, groups, types)
		return page
	}

	place := func(p domain.Piece) int {
		if page.Tab == "" {
			return 0
		}
		return slices.IndexFunc(groups, func(g domain.Group) bool { return g.Name == types.group(p).Name })
	}
	slices.SortStableFunc(found, func(a, b domain.Piece) int {
		if page.View == news {
			return cmp.Compare(b.ID, a.ID)
		}
		return cmp.Or(place(a)-place(b), btoi(b.Official)-btoi(a.Official), cmp.Compare(a.ID, b.ID))
	})
	page.Shown = len(found)
	page.Heading = cmp.Or(page.Group, views[page.View], page.Tab, "Resultado")
	page.Cards = cards(found)
	if page.View == toCheck {
		for i, p := range found {
			page.Cards[i].Doubt = p.Doubt
		}
	}
	return page
}

func tabsOf(all []domain.Piece, groups []domain.Group, types catalog) []string {
	var tabs []string
	for _, g := range groups {
		used := slices.ContainsFunc(all, func(p domain.Piece) bool { return types.group(p).Tab == g.Tab })
		if used && !slices.Contains(tabs, g.Tab) {
			tabs = append(tabs, g.Tab)
		}
	}
	return tabs
}

func (page *closetPage) setTabs(tabs []string, asked string) {
	page.Tabs = []link{{Label: "Tudo", URL: pageURL()}}
	for _, name := range append(tabs, looks) {
		current := page.View == "" && domain.SameName(name, asked)
		if current {
			page.Tab = name
		}
		page.Tabs = append(page.Tabs, link{name, pageURL("aba", name), current})
	}
	page.Tabs[0].Current = page.Tab == "" && page.View == ""
}

func (page *closetPage) setGroups(base []domain.Piece, groups []domain.Group, types catalog, asked string) {
	if page.Tab == "" {
		return
	}
	for _, g := range groups {
		if g.Tab == page.Tab && slices.ContainsFunc(base, func(p domain.Piece) bool { return types.group(p).Name == g.Name }) {
			page.Groups = append(page.Groups, link{g.Name, pageURL("aba", page.Tab, "grupo", g.Name), g.Name == asked})
		}
	}
}

func optionsOf(ps []domain.Piece, values func(domain.Piece) []string, asked []string) []option {
	uses := map[string]int{}
	for _, p := range ps {
		for _, v := range values(p) {
			uses[v]++
		}
	}
	names := slices.SortedFunc(maps.Keys(uses), func(a, b string) int {
		return cmp.Or(uses[b]-uses[a], domain.CompareNames(a, b))
	})
	out := make([]option, len(names))
	for i, name := range names {
		out[i] = option{name, slices.Contains(asked, name)}
	}
	return out
}

func keep(ps []domain.Piece, wanted func(domain.Piece) bool) []domain.Piece {
	return slices.DeleteFunc(slices.Clone(ps), func(p domain.Piece) bool { return !wanted(p) })
}

func cards(ps []domain.Piece) []card {
	var out []card
	for _, p := range ps {
		c := card{ID: p.ID, Name: p.Name, Brand: p.Brand, Price: priceText(p.PriceCents)}
		if len(p.Photos) > 0 {
			c.Photo = photoURL(p.Photos[0])
		}
		out = append(out, c)
	}
	return out
}

func photoURL(id string) string { return "fotos/" + id + ".jpg" }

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
