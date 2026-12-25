package domain

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

const (
	maxLink    = 2000
	maxPhotos  = 10
	maxNames   = 20
	maxDetails = 20
	maxPrice   = 100_000_00
	maxWarmth  = 30
)

var (
	ErrPieceNotFound  = UserError("peça não encontrada")
	ErrNoChange       = UserError("nada mudou: a peça já está assim")
	ErrNoName         = UserError("a peça precisa de um nome")
	ErrTooManyNames   = UserError(fmt.Sprintf("o limite é %d cores, temperaturas ou ocasiões por peça", maxNames))
	ErrTooManyDetails = UserError(fmt.Sprintf("o limite é %d detalhes por peça", maxDetails))
	ErrBadLink        = UserError(fmt.Sprintf("o link precisa ser um endereço completo, começando com https:// ou http://, de até %d caracteres", maxLink))
	ErrBadPrice       = UserError("o preço precisa ser em centavos de euro, de 0 a 10000000 (€100.000,00)")
	ErrBadLayer       = UserError("a posição precisa ser 1 (na pele), 2 (no meio) ou 3 (por fora); 0 apaga")
	ErrBadWarmth      = UserError(fmt.Sprintf("o quanto a peça esquenta precisa ser de 1 a %d graus; 0 apaga", maxWarmth))
	ErrTooManyPhotos  = UserError(fmt.Sprintf("o limite é %d fotos por peça", maxPhotos))
)

type Piece struct {
	ID         int64
	Name       string
	Type       string
	Colors     []string
	Weathers   []string
	Occasions  []string
	Brand      string
	Doubt      string
	Link       string
	LinkText   string
	PriceCents int64 // in euros; 0 if unknown
	Layer      int64 // 1 on the skin, 2 in the middle, 3 outside; 0 if unknown
	Warmth     int64 // in °C, on top of a T-shirt; 0 if unknown
	Details    map[string]string
	Official   bool
	Photos     []string
	Removed    bool
}

// Edit changes only the fields that are set. A list that isn't nil replaces the
// current one, so an empty one clears it.
type Edit struct {
	Name, Type, Brand, Doubt, Link, LinkText *string
	PriceCents, Layer, Warmth                *int64
	Official                                 *bool
	Details                                  map[string]string
	Colors, Weathers, Occasions, Photos      []string
	AddPhotos, RemovePhotos                  []string
}

func (p Piece) With(e Edit) Piece {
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
	for _, f := range []struct{ dst, src *int64 }{{&p.PriceCents, e.PriceCents}, {&p.Layer, e.Layer}, {&p.Warmth, e.Warmth}} {
		if f.src != nil {
			*f.dst = *f.src
		}
	}
	if e.Official != nil {
		p.Official = *e.Official
	}
	p.Details = mergeDetails(p.Details, e.Details)
	kept := slices.Clone(p.Photos)
	if e.Photos != nil {
		kept = slices.Clone(e.Photos)
	}
	kept = slices.DeleteFunc(kept, func(id string) bool { return slices.Contains(e.RemovePhotos, id) })
	photos := append(kept, e.AddPhotos...)
	if e.Official == nil && !slices.Equal(first(p.Photos), first(photos)) {
		p.Official = false
	}
	p.Photos = photos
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
			if from[label] == "" {
				delete(out, spelling[key])
			} else {
				out[spelling[key]] = from[label]
			}
		}
	}
	return out
}

func (p Piece) Validated() (Piece, error) {
	p.Colors, p.Weathers, p.Occasions = unique(p.Colors), unique(p.Weathers), unique(p.Occasions)
	p.Details = mergeDetails(nil, p.Details)
	p.Photos = unique(p.Photos)
	p.Official = p.Official && len(p.Photos) > 0
	if p.Link == "" {
		p.LinkText = ""
	}
	switch {
	case strings.TrimSpace(p.Name) == "":
		return p, ErrNoName
	case max(len(p.Colors), len(p.Weathers), len(p.Occasions)) > maxNames:
		return p, ErrTooManyNames
	case len(p.Details) > maxDetails:
		return p, ErrTooManyDetails
	case p.Link != "" && !validLink(p.Link):
		return p, ErrBadLink
	case p.PriceCents < 0 || p.PriceCents > maxPrice:
		return p, ErrBadPrice
	case p.Layer < 0 || p.Layer > 3:
		return p, ErrBadLayer
	case p.Warmth < 0 || p.Warmth > maxWarmth:
		return p, ErrBadWarmth
	case len(p.Photos) > maxPhotos:
		return p, ErrTooManyPhotos
	}
	return p, nil
}

func first(photos []string) []string { return photos[:min(1, len(photos))] }

func unique[T comparable](values []T) []T {
	out, seen := []T{}, map[T]bool{}
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func validLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= maxLink && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != ""
}
