package mcp

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const (
	maxText        = 200
	defaultChanges = 20
	maxChanges     = 100
)

var errTextTooLong = fmt.Errorf("texto longo demais: o limite é %d caracteres por campo", maxText)

func (in addInput) piece() (domain.Piece, error) {
	var c cleaner
	return domain.Piece{
		Name: c.text(in.Name), Type: capitalize(c.text(in.Type)), Brand: c.text(in.Brand), Doubt: c.text(in.Doubt),
		Colors: c.names(in.Colors), Weathers: c.names(in.Weathers), Occasions: c.names(in.Occasions),
		Link: strings.TrimSpace(in.Link), LinkText: c.text(in.LinkText), PriceCents: in.PriceCents,
		Details: c.details(in.Details), Official: in.Official, Photos: in.Photos,
	}, c.err
}

func (in editInput) edit() (domain.Edit, error) {
	var c cleaner
	return domain.Edit{
		Name: ifSent(in.Name, c.text), Type: ifSent(ifSent(in.Type, c.text), capitalize), Brand: ifSent(in.Brand, c.text), Doubt: ifSent(in.Doubt, c.text),
		Colors: c.names(in.Colors), Weathers: c.names(in.Weathers), Occasions: c.names(in.Occasions),
		Link: ifSent(in.Link, strings.TrimSpace), LinkText: ifSent(in.LinkText, c.text), PriceCents: in.PriceCents,
		Details: c.details(in.Details), Official: in.Official, AddPhotos: in.AddPhotos, RemovePhotos: in.RemovePhotos,
	}, c.err
}

func (in historyInput) limit() int {
	return min(cmp.Or(max(in.Limit, 0), defaultChanges), maxChanges)
}

type cleaner struct{ err error }

func (c *cleaner) text(s string) string {
	s = strings.Join(strings.Fields(strings.ToValidUTF8(s, "")), " ")
	if utf8.RuneCountInString(s) > maxText {
		c.err = errTextTooLong
	}
	return s
}

func (c *cleaner) names(values []string) []string {
	if values == nil {
		return nil
	}
	out := []string{}
	for _, v := range values {
		for _, name := range strings.FieldsFunc(v, func(r rune) bool { return strings.ContainsRune(",;/", r) }) {
			if name = c.text(name); name != "" {
				out = append(out, capitalize(name))
			}
		}
	}
	return out
}

func (c *cleaner) details(sent map[string]string) map[string]string {
	out := map[string]string{}
	for _, label := range slices.Sorted(maps.Keys(sent)) {
		if clean := capitalize(c.text(label)); clean != "" {
			out[clean] = c.text(sent[label])
		}
	}
	return out
}

func ifSent(s *string, clean func(string) string) *string {
	if s == nil {
		return nil
	}
	out := clean(*s)
	return &out
}

func capitalize(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
}
