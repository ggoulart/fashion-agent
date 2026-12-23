package domain

import "strings"

type Filter struct {
	Text                           string
	Type, Color, Weather, Occasion string
	Removed                        bool
}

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
