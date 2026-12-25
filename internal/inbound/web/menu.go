package web

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const (
	news    = "novidades"
	toCheck = "conferir"
)

var views = map[string]string{news: "Novidades", toCheck: "Para conferir"}

type (
	menuCloset struct {
		Name, URL string
		Pieces    int
		Current   bool
	}
	menu struct {
		Name, Initial, Family string
		Closet, Home          string
		Own                   bool
		Closets               []menuCloset
		Sections              []link
		News, ToCheck         *link
		Themes                []theme
		Theme, Page           string
	}
)

// newMenu links to the closet open now. The page at "here", relative to that
// closet, is marked as the current one.
func newMenu(own, opened domain.Info, visible []domain.Summary, all []domain.Piece, groups []domain.Group, here string) menu {
	base := "/" + opened.Slug + "/"
	entry := func(label, url string) link {
		return link{label, base + strings.TrimPrefix(url, "./"), url == here}
	}

	m := menu{Name: ownerOf(own), Family: own.Family, Closet: opened.Name, Home: base, Own: own.ID == opened.ID}
	first, _ := utf8.DecodeRuneInString(m.Name)
	m.Initial = strings.ToUpper(string(first))

	if len(visible) > 1 {
		for _, c := range visible {
			item := menuCloset{ownerOf(c.Info), "/" + c.Slug + "/", c.Pieces, c.ID == opened.ID}
			if c.ID == own.ID {
				item.Name = "Meu closet"
				m.Closets = slices.Insert(m.Closets, 0, item)
			} else {
				m.Closets = append(m.Closets, item)
			}
		}
	}

	m.Sections = []link{entry("Tudo", pageURL())}
	for _, name := range append(tabsOf(all, groups, newCatalog(groups)), looks) {
		m.Sections = append(m.Sections, entry(name, pageURL("aba", name)))
	}
	if len(all) > 0 {
		l := entry(views[news], pageURL("ver", news))
		m.News = &l
	}
	if slices.ContainsFunc(all, inDoubt) {
		l := entry(views[toCheck], pageURL("ver", toCheck))
		m.ToCheck = &l
	}
	return m
}

func (m menu) at(r *http.Request) menu {
	m.Themes, m.Theme, m.Page = themes, themeOf(r), r.URL.RequestURI()
	return m
}

func ownerOf(c domain.Info) string {
	return cmp.Or(strings.TrimPrefix(c.Name, "Closet "), c.Name)
}

func inDoubt(p domain.Piece) bool { return p.Doubt != "" }
