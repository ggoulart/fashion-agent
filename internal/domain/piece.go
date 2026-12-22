// Package domain holds the closet's rules. It knows nothing about MCP, HTTP,
// SQL or files: those live in internal/inbound and internal/outbound.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxText   = 200
	maxLink   = 2000
	maxPhotos = 10
)

// These messages are shown to the person as they are.
var (
	ErrPieceNotFound = errors.New("peça não encontrada")
	ErrNoChange      = errors.New("nada mudou: a peça já está assim")
	ErrNoName        = errors.New("a peça precisa de um nome")
	ErrTextTooLong   = fmt.Errorf("texto longo demais: o limite é %d caracteres por campo", maxText)
	ErrBadLink       = fmt.Errorf("o link precisa ser um endereço completo, começando com https:// ou http://, de até %d caracteres", maxLink)
	ErrTooManyPhotos = fmt.Errorf("o limite é %d fotos por peça", maxPhotos)
)

// Piece is one piece of clothing. Weather and Occasion may hold several
// values separated by commas.
type Piece struct {
	N        int64
	Name     string
	Type     string
	Color    string
	Weather  string
	Occasion string
	Brand    string
	Doubt    string // what is still to be confirmed about it
	Link     string // web address of the piece in a shop
	LinkText string // what to show for Link, such as the shop and price
	Photos   []string
	Removed  bool
}

// Edit changes only the fields that are set.
type Edit struct {
	Name, Type, Color, Weather, Occasion, Brand, Doubt, Link, LinkText *string
	AddPhotos, RemovePhotos                                            []string
}

func (p Piece) with(e Edit) Piece {
	for _, f := range []struct{ dst, src *string }{
		{&p.Name, e.Name}, {&p.Type, e.Type}, {&p.Color, e.Color}, {&p.Weather, e.Weather},
		{&p.Occasion, e.Occasion}, {&p.Brand, e.Brand}, {&p.Doubt, e.Doubt},
		{&p.Link, e.Link}, {&p.LinkText, e.LinkText},
	} {
		if f.src != nil {
			*f.dst = *f.src
		}
	}
	kept := slices.DeleteFunc(slices.Clone(p.Photos), func(id string) bool { return slices.Contains(e.RemovePhotos, id) })
	p.Photos = append(kept, e.AddPhotos...)
	return p
}

// clean normalizes spacing, drops repeated photos and a link text without a
// link, and checks the limits.
func (p Piece) clean() (Piece, error) {
	for _, f := range []*string{&p.Name, &p.Type, &p.Color, &p.Weather, &p.Occasion, &p.Brand, &p.Doubt, &p.LinkText} {
		*f = strings.Join(strings.Fields(strings.ToValidUTF8(*f, "")), " ")
		if utf8.RuneCountInString(*f) > maxText {
			return p, ErrTextTooLong
		}
	}
	if p.Name == "" {
		return p, ErrNoName
	}
	if p.Link = strings.TrimSpace(p.Link); p.Link == "" {
		p.LinkText = ""
	} else if !validLink(p.Link) {
		return p, ErrBadLink
	}
	photos := []string{}
	for _, id := range p.Photos {
		if !slices.Contains(photos, id) {
			photos = append(photos, id)
		}
	}
	if len(photos) > maxPhotos {
		return p, ErrTooManyPhotos
	}
	p.Photos = photos
	return p, nil
}

// validLink accepts only web addresses, since the link will be clickable.
func validLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= maxLink && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != ""
}

// Filter narrows a search. Matches ignore case, accents and hyphens.
type Filter struct {
	Text                           string // words that must all appear, in any field
	Type, Color, Weather, Occasion string
	Removed                        bool // only removed pieces instead of only current ones
}

func (f Filter) match(p Piece) bool {
	all := fold(strings.Join([]string{p.Name, p.Type, p.Color, p.Weather, p.Occasion, p.Brand, p.Doubt, p.LinkText}, " "))
	for _, word := range strings.Fields(fold(f.Text)) {
		if !strings.Contains(all, word) {
			return false
		}
	}
	has := func(text, want string) bool { return strings.Contains(fold(text), fold(want)) }
	return has(p.Type, f.Type) && has(p.Color, f.Color) && has(p.Weather, f.Weather) && has(p.Occasion, f.Occasion)
}

var unaccent = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c", "-", " ")

// fold makes "Meia-estação" and "meia estacao" equal.
func fold(s string) string {
	return strings.Join(strings.Fields(unaccent.Replace(strings.ToLower(s))), " ")
}
