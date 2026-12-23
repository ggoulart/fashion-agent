package domain

import (
	"fmt"
	"slices"
	"strings"
)

type Kind string

const (
	Types     Kind = "tipo"
	Brands    Kind = "marca"
	Colors    Kind = "cor"
	Weathers  Kind = "temperatura"
	Occasions Kind = "ocasião"
)

const (
	ErrUnknownKind   = UserError("a categoria precisa ser tipo, marca, cor, temperatura ou ocasião")
	ErrFixedWeathers = UserError("a lista de temperaturas é fixa")
	ErrNoCategory    = UserError("a categoria precisa de um nome")
	ErrCategoryInUse = UserError("essa categoria está em uso em alguma peça, talvez removida")
)

func ParseKind(s string) (Kind, error) {
	for _, k := range []Kind{Types, Brands, Colors, Weathers, Occasions} {
		if SameName(string(k), s) {
			return k, nil
		}
	}
	return "", ErrUnknownKind
}

func CheckNewCategory(known map[Kind][]string, kind Kind, name string) error {
	if kind == Weathers {
		return ErrFixedWeathers
	}
	if name == "" {
		return ErrNoCategory
	}
	for _, other := range known[kind] {
		if SameName(other, name) {
			return UserError(fmt.Sprintf("já existe %q em %s: use esse nome", other, kind))
		}
	}
	return nil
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
	return UserError(fmt.Sprintf("%q não está cadastrado em %s. Nomes aceitos: %s", name, kind, strings.Join(accepted, ", ")))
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
