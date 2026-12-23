// Package domain holds the closet's rules. It knows nothing about MCP, HTTP,
// SQL or files: those live in internal/inbound and internal/outbound.
package domain

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxText    = 200
	maxLink    = 2000
	maxPhotos  = 10
	maxNames   = 20
	maxDetails = 20
	maxPrice   = 100_000_00 // cents
)

// These messages are shown to the person as they are.
var (
	ErrPieceNotFound  = errors.New("peça não encontrada")
	ErrNoChange       = errors.New("nada mudou: a peça já está assim")
	ErrNoName         = errors.New("a peça precisa de um nome")
	ErrTextTooLong    = fmt.Errorf("texto longo demais: o limite é %d caracteres por campo", maxText)
	ErrTooManyNames   = fmt.Errorf("o limite é %d cores, temperaturas ou ocasiões por peça", maxNames)
	ErrTooManyDetails = fmt.Errorf("o limite é %d detalhes por peça", maxDetails)
	ErrBadLink        = fmt.Errorf("o link precisa ser um endereço completo, começando com https:// ou http://, de até %d caracteres", maxLink)
	ErrBadPrice       = errors.New("o preço precisa ser em centavos de euro, de 0 a 10000000 (€100.000,00)")
	ErrTooManyPhotos  = fmt.Errorf("o limite é %d fotos por peça", maxPhotos)
)

// Piece is one piece of clothing. Type, Brand, Colors, Weathers and Occasions
// are categories shared between pieces: the store keeps one spelling of each.
type Piece struct {
	ID         int64 // the number people know it by; each closet counts from 1
	Name       string
	Type       string
	Colors     []string // the main one first
	Weathers   []string
	Occasions  []string
	Brand      string
	Doubt      string            // what is still to be confirmed about it
	Link       string            // web address of the piece in a shop
	LinkText   string            // what to show for Link, such as the product's name there
	PriceCents int64             // in euros; 0 if unknown
	Details    map[string]string // what the shop says about it, such as "Material": "100% algodão"
	Official   bool              // the first photo is the shop's
	Photos     []string
	Removed    bool
}

// Edit changes only the fields that are set. A list that isn't nil replaces the
// current one, so an empty one clears it.
type Edit struct {
	Name, Type, Brand, Doubt, Link, LinkText *string
	PriceCents                               *int64
	Official                                 *bool
	Details                                  map[string]string // only these labels change; an empty value removes one
	Colors, Weathers, Occasions              []string
	AddPhotos, RemovePhotos                  []string
}

func (p Piece) with(e Edit) Piece {
	for _, f := range []struct{ dst, src *string }{
		{&p.Name, e.Name}, {&p.Type, e.Type}, {&p.Brand, e.Brand}, {&p.Doubt, e.Doubt},
		{&p.Link, e.Link}, {&p.LinkText, e.LinkText},
	} {
		if f.src != nil {
			*f.dst = *f.src
		}
	}
	for _, f := range []struct {
		dst *[]string
		src []string
	}{{&p.Colors, e.Colors}, {&p.Weathers, e.Weathers}, {&p.Occasions, e.Occasions}} {
		if f.src != nil {
			*f.dst = f.src
		}
	}
	if e.PriceCents != nil {
		p.PriceCents = *e.PriceCents
	}
	if e.Official != nil {
		p.Official = *e.Official
	}
	p.Details = mergeDetails(p.Details, e.Details)
	kept := slices.DeleteFunc(slices.Clone(p.Photos), func(id string) bool { return slices.Contains(e.RemovePhotos, id) })
	p.Photos = append(kept, e.AddPhotos...)
	return p
}

// mergeDetails returns a new map: the current details may be in the history.
func mergeDetails(now, changes map[string]string) map[string]string {
	out, spelling := map[string]string{}, map[string]string{}
	for _, from := range []map[string]string{now, changes} {
		for _, label := range slices.Sorted(maps.Keys(from)) {
			key := fold(label)
			if _, ok := spelling[key]; !ok {
				spelling[key] = label
			}
			out[spelling[key]] = from[label]
		}
	}
	return out
}

// clean normalizes spacing and lists, drops repeated photos and a link text without a
// link, and checks the limits.
func (p Piece) clean() (Piece, error) {
	for _, f := range []*string{&p.Name, &p.Type, &p.Brand, &p.Doubt, &p.LinkText} {
		*f = tidy(*f)
		if utf8.RuneCountInString(*f) > maxText {
			return p, ErrTextTooLong
		}
	}
	p.Type = capitalize(p.Type)
	for _, f := range []*[]string{&p.Colors, &p.Weathers, &p.Occasions} {
		*f = Categories(*f...)
		if len(*f) > maxNames {
			return p, ErrTooManyNames
		}
		for _, name := range *f {
			if utf8.RuneCountInString(name) > maxText {
				return p, ErrTextTooLong
			}
		}
	}
	details := map[string]string{}
	for label, value := range p.Details {
		if label, value = capitalize(tidy(label)), tidy(value); label == "" || value == "" {
			continue
		}
		if max(utf8.RuneCountInString(label), utf8.RuneCountInString(value)) > maxText {
			return p, ErrTextTooLong
		}
		if details[label] = value; len(details) > maxDetails {
			return p, ErrTooManyDetails
		}
	}
	p.Details = details
	if p.Name == "" {
		return p, ErrNoName
	}
	if p.Link = strings.TrimSpace(p.Link); p.Link == "" {
		p.LinkText = ""
	} else if !validLink(p.Link) {
		return p, ErrBadLink
	}
	if p.PriceCents < 0 || p.PriceCents > maxPrice {
		return p, ErrBadPrice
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

// Categories splits values such as "Calor, meia estação" into single names,
// capitalized and without repetitions. It stops at the first name over the
// limit, so that a huge list costs little to refuse.
func Categories(values ...string) []string {
	out, seen := []string{}, map[string]bool{"": true}
	for _, v := range values {
		for _, name := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == '/' }) {
			name = capitalize(tidy(name))
			if key := fold(name); !seen[key] {
				seen[key] = true
				if out = append(out, name); len(out) > maxNames {
					return out
				}
			}
		}
	}
	return out
}

// SameName tells whether two spellings mean the same category: case, accents
// and hyphens don't matter.
func SameName(a, b string) bool { return fold(a) == fold(b) }

func tidy(s string) string { return strings.Join(strings.Fields(strings.ToValidUTF8(s, "")), " ") }

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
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

// Apply returns the pieces that match, in the same order. It leaves Removed to
// whoever read the pieces.
func (f Filter) Apply(pieces []Piece) []Piece {
	found := []Piece{}
	for _, p := range pieces {
		if f.match(p) {
			found = append(found, p)
		}
	}
	return found
}

func (f Filter) match(p Piece) bool {
	colors, weathers, occasions := strings.Join(p.Colors, ", "), strings.Join(p.Weathers, ", "), strings.Join(p.Occasions, ", ")
	all := fold(strings.Join([]string{p.Name, p.Type, colors, weathers, occasions, p.Brand, p.Doubt, p.LinkText}, " "))
	for label, value := range p.Details {
		all += " " + fold(label+" "+value)
	}
	for _, word := range strings.Fields(fold(f.Text)) {
		if !strings.Contains(all, word) {
			return false
		}
	}
	has := func(text, want string) bool { return strings.Contains(fold(text), fold(want)) }
	return has(p.Type, f.Type) && has(colors, f.Color) && has(weathers, f.Weather) && has(occasions, f.Occasion)
}

var unaccent = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c", "-", " ")

// CompareNames orders names the way a person expects: "Básico" before "Bota".
func CompareNames(a, b string) int { return cmp.Or(cmp.Compare(fold(a), fold(b)), cmp.Compare(a, b)) }

// fold makes "Meia-estação" and "meia estacao" equal.
func fold(s string) string {
	return strings.Join(strings.Fields(unaccent.Replace(strings.ToLower(s))), " ")
}
