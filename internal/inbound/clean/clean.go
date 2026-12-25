// Package clean tidies the text that arrives from people and from Claude.
package clean

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const MaxText = 200

var ErrTooLong = domain.UserError(fmt.Sprintf("texto longo demais: o limite é %d caracteres por campo", MaxText))

// Fields keeps the error found in any of the fields it cleaned.
type Fields struct{ Err error }

func (f *Fields) Text(s string) string {
	s = strings.Join(strings.Fields(strings.ToValidUTF8(s, "")), " ")
	if utf8.RuneCountInString(s) > MaxText {
		f.Err = ErrTooLong
	}
	return s
}

func (f *Fields) Names(sent []string) []string {
	if sent == nil {
		return nil
	}
	out := []string{}
	for _, name := range sent {
		if name = f.Text(name); name != "" {
			out = append(out, name)
		}
	}
	return out
}

func (f *Fields) Details(sent map[string]string) map[string]string {
	out := map[string]string{}
	for _, label := range slices.Sorted(maps.Keys(sent)) {
		if name := Capitalize(f.Text(label)); name != "" {
			out[name] = f.Text(sent[label])
		}
	}
	return out
}

func IfSent(s *string, clean func(string) string) *string {
	if s == nil {
		return nil
	}
	out := clean(*s)
	return &out
}

func Capitalize(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
}
