package domain

import (
	"context"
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

type Categories interface {
	CategoryNames(ctx context.Context) (map[Kind][]string, error)
	AddCategory(ctx context.Context, kind Kind, name string) error
	RemoveUnusedCategory(ctx context.Context, kind Kind, name string) error
}

func ParseKind(s string) (Kind, error) {
	for _, k := range []Kind{Types, Brands, Colors, Weathers, Occasions} {
		if SameName(string(k), s) {
			return k, nil
		}
	}
	return "", ErrUnknownKind
}

func (c *Closet) Categories(ctx context.Context) (map[Kind][]string, error) {
	return c.categories.CategoryNames(ctx)
}

func (c *Closet) CreateCategory(ctx context.Context, kind Kind, name string) error {
	if kind == Weathers {
		return ErrFixedWeathers
	}
	if name == "" {
		return ErrNoCategory
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return err
	}
	for _, other := range known[kind] {
		if SameName(other, name) {
			return UserError(fmt.Sprintf("já existe %q em %s: use esse nome", other, kind))
		}
	}
	return c.categories.AddCategory(ctx, kind, name)
}

func (c *Closet) RemoveCategory(ctx context.Context, kind Kind, name string) error {
	if kind == Weathers {
		return ErrFixedWeathers
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(known[kind], name) {
		return unknownCategory(kind, name, known[kind])
	}
	return c.categories.RemoveUnusedCategory(ctx, kind, name)
}

func unknownCategory(kind Kind, name string, accepted []string) error {
	return UserError(fmt.Sprintf("%q não está cadastrado em %s. Nomes aceitos: %s", name, kind, strings.Join(accepted, ", ")))
}

func (p Piece) checkCategories(known map[Kind][]string) error {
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
