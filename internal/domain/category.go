package domain

import (
	"fmt"
	"slices"
	"strings"
)

type Kind string

const (
	Types     Kind = "type"
	Brands    Kind = "brand"
	Colors    Kind = "color"
	Weathers  Kind = "weather"
	Occasions Kind = "occasion"
)

// label is the name of the kind in messages for the person.
func (k Kind) label() string {
	return map[Kind]string{Types: "tipo", Brands: "marca", Colors: "cor", Weathers: "temperatura", Occasions: "ocasião"}[k]
}

type Category struct {
	Kind  Kind
	Name  string
	Group string // only types have one
}

type Group struct {
	Name, Tab string
	Types     []string
}

const (
	ErrUnknownKind   = UserError("a categoria precisa ser type (tipo), brand (marca), color (cor), weather (temperatura) ou occasion (ocasião)")
	ErrFixedWeathers = UserError("a lista de temperaturas é fixa")
	ErrNoCategory    = UserError("a categoria precisa de um nome")
	ErrCategoryInUse = UserError("essa categoria está em uso em alguma peça ou look, talvez removido")
)

func ParseKind(s string) (Kind, error) {
	for _, k := range []Kind{Types, Brands, Colors, Weathers, Occasions} {
		if SameName(string(k), s) {
			return k, nil
		}
	}
	return "", ErrUnknownKind
}

func (c Category) CheckNew(known map[Kind][]string, groups []Group) error {
	if c.Kind == Weathers {
		return ErrFixedWeathers
	}
	if c.Name == "" {
		return ErrNoCategory
	}
	for _, other := range known[c.Kind] {
		if SameName(other, c.Name) {
			return UserError(fmt.Sprintf("já existe %q em %s: use esse nome", other, c.Kind.label()))
		}
	}
	if c.Kind == Types && !slices.ContainsFunc(groups, func(g Group) bool { return g.Name == c.Group }) {
		return unknownGroup(groups)
	}
	return nil
}

func unknownGroup(groups []Group) error {
	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = g.Name
	}
	return UserError("um tipo novo precisa de um destes grupos: " + strings.Join(names, ", "))
}

func CheckRemovableCategory(known map[Kind][]string, kind Kind, name string) error {
	if kind == Weathers {
		return ErrFixedWeathers
	}
	if !slices.Contains(known[kind], name) {
		return unknownCategory(kind, name, known[kind])
	}
	return nil
}

func unknownCategory(kind Kind, name string, accepted []string) error {
	return UserError(fmt.Sprintf("%q não está cadastrado em %s. Nomes aceitos: %s", name, kind.label(), strings.Join(accepted, ", ")))
}

func (p Piece) CheckCategories(known map[Kind][]string) error {
	for _, f := range []struct {
		kind  Kind
		names []string
	}{{Types, []string{p.Type}}, {Brands, []string{p.Brand}}, {Colors, p.Colors}, {Weathers, p.Weathers}, {Occasions, p.Occasions}} {
		for _, name := range f.names {
			if name != "" && !slices.Contains(known[f.kind], name) {
				return unknownCategory(f.kind, name, known[f.kind])
			}
		}
	}
	return nil
}
