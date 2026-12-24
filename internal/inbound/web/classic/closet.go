package classic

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
	looks   = "Looks"
	clothes = "Roupas"
	few     = 8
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
		Key, Label    string
		Options, More []option
		MoreOpen      bool
	}
	card struct {
		ID          int64
		Name, Photo string
		Whole       bool
		Doubt       string
	}
	section struct {
		Name, URL string
		Cards     []card
	}
	closetPage struct {
		Menu              menu
		Title             string
		Tabs              []link
		Tab, Group, Text  string
		View              string
		Dimensions        []dimension
		Chosen            []link
		ClearURL, BackURL string
		Looks             bool
		LookFilters       []link
		LookCards         []lookCard
		Sections          []section
		Grid              bool
		Shown, Total      int
		Here              string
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
	if page.View != "" {
		page.BackURL = pageURL()
	}
	if page.View == toCheck {
		base = keep(base, inDoubt)
	}
	if g := q.Get("grupo"); page.View == "" && slices.ContainsFunc(base, func(p domain.Piece) bool { return types.group(p).Name == g }) {
		page.Group, page.BackURL = g, pageURL("aba", page.Tab)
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
			page.Dimensions = append(page.Dimensions, newDimension(d.key, d.label, options))
		}
		if len(chosen) > 0 {
			found = keep(found, func(p domain.Piece) bool {
				return slices.ContainsFunc(d.values(p), func(v string) bool { return slices.Contains(chosen, v) })
			})
		}
	}
	page.ClearURL = pageURL("aba", page.Tab, "grupo", page.Group, "ver", page.View)

	slices.SortStableFunc(found, func(a, b domain.Piece) int {
		if page.View == news {
			return cmp.Compare(b.ID, a.ID)
		}
		return cmp.Or(btoi(b.Official)-btoi(a.Official), cmp.Compare(a.ID, b.ID))
	})
	page.Shown = len(found)

	if page.View != "" || page.Group != "" || page.Text != "" || len(page.Chosen) > 0 {
		page.Grid = true
		if len(found) > 0 {
			page.Sections = []section{{Name: cmp.Or(page.Group, views[page.View], "Resultado"), Cards: cards(found, types)}}
			if page.View == toCheck {
				for i, p := range found {
					page.Sections[0].Cards[i].Doubt = p.Doubt
				}
			}
		}
		return page
	}
	for _, g := range append(slices.Clone(groups), types.group(domain.Piece{})) {
		if in := keep(found, func(p domain.Piece) bool { return types.group(p).Name == g.Name }); len(in) > 0 {
			page.Sections = append(page.Sections, section{g.Name, pageURL("aba", page.Tab, "grupo", g.Name), cards(in, types)})
		}
	}
	page.Grid = len(page.Sections) == 1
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

func newDimension(key, label string, options []option) dimension {
	d := dimension{Key: key, Label: label, Options: options}
	if len(options) > few+2 {
		d.Options, d.More = options[:few], options[few:]
		d.MoreOpen = slices.ContainsFunc(d.More, func(o option) bool { return o.Checked })
	}
	return d
}

func keep(ps []domain.Piece, wanted func(domain.Piece) bool) []domain.Piece {
	return slices.DeleteFunc(slices.Clone(ps), func(p domain.Piece) bool { return !wanted(p) })
}

func cards(ps []domain.Piece, types catalog) []card {
	var out []card
	for _, p := range ps {
		c := card{ID: p.ID, Name: p.Name, Whole: types.group(p).Tab != clothes}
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
