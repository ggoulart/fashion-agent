package domain

import (
	"fmt"
	"slices"
	"strings"
)

const (
	minWorn = 2
	maxWorn = 12

	coats = "Casacos"
)

var (
	ErrLookNotFound = UserError("look não encontrado")
	ErrNoLookChange = UserError("nada mudou: o look já está assim")
	ErrNoLookName   = UserError("o look precisa de um nome")
	ErrBadLookSize  = UserError(fmt.Sprintf("um look precisa de %d a %d peças diferentes", minWorn, maxWorn))
)

type Look struct {
	ID        int64
	Name      string
	Note      string
	Occasions []string
	Pieces    []int64 // from the outside in and from top to bottom
	Removed   bool
}

// LookEdit changes only the fields that are set, like Edit.
type LookEdit struct {
	Name, Note *string
	Occasions  []string
	Pieces     []int64
	Removed    *bool
}

func (l Look) With(e LookEdit) Look {
	if e.Name != nil {
		l.Name = *e.Name
	}
	if e.Note != nil {
		l.Note = *e.Note
	}
	if e.Occasions != nil {
		l.Occasions = e.Occasions
	}
	if e.Pieces != nil {
		l.Pieces = e.Pieces
	}
	if e.Removed != nil {
		l.Removed = *e.Removed
	}
	return l
}

func (l Look) Validated(known map[Kind][]string) (Look, error) {
	l.Occasions, l.Pieces = unique(l.Occasions), unique(l.Pieces)
	switch {
	case strings.TrimSpace(l.Name) == "":
		return l, ErrNoLookName
	case len(l.Occasions) > maxNames:
		return l, ErrTooManyNames
	case len(l.Pieces) < minWorn || len(l.Pieces) > maxWorn:
		return l, ErrBadLookSize
	}
	return l, Piece{Occasions: l.Occasions}.CheckCategories(known)
}

// Outfit is a look with the pieces that are still in the closet.
type Outfit struct {
	Look
	Worn    []Piece
	Missing []int64
	// GoodTo is the lowest °C the look is good for; it means nothing unless Known.
	GoodTo int64
	Known  bool
	Usage  Usage
}

func (l Look) Dress(inCloset map[int64]Piece, groups []Group, tshirtTemp int64) Outfit {
	o := Outfit{Look: l, GoodTo: tshirtTemp, Known: tshirtTemp > 0}
	var warmth int64
	for _, id := range l.Pieces {
		p, ok := inCloset[id]
		if !ok {
			o.Missing = append(o.Missing, id)
			continue
		}
		o.Worn = append(o.Worn, p)
		warmth += p.Warmth
		if p.Warmth == 0 && isCoat(p, groups) {
			o.Known = false
		}
	}
	o.GoodTo -= warmth
	o.Known = o.Known && warmth > 0 && len(o.Missing) == 0
	return o
}

func isCoat(p Piece, groups []Group) bool {
	return slices.ContainsFunc(groups, func(g Group) bool { return g.Name == coats && slices.Contains(g.Types, p.Type) })
}
