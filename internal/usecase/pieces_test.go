package usecase

import (
	"errors"
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestEditChangesOnlyWhatWasGiven(t *testing.T) {
	c := newCloset(t)
	n := add(t, c, domain.Piece{Name: "Calça reta", Colors: []string{"Azul"}, Brand: "X", Photos: []string{"a", "a", "b"}}).After.ID
	color, brand := []string{"Preto"}, ""
	ch, err := c.Edit(t.Context(), "ela", n, domain.Edit{Colors: color, Brand: &brand, AddPhotos: []string{"c"}, RemovePhotos: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	p := ch.After
	if p.Name != "Calça reta" || strings.Join(p.Colors, ",") != "Preto" || p.Brand != "" || strings.Join(p.Photos, "") != "bc" {
		t.Errorf("after edit: %+v", p)
	}
	if strings.Join(ch.Before.Colors, ",") != "Azul" || strings.Join(ch.Before.Photos, "") != "ab" {
		t.Errorf("history lost the old values: %+v", ch.Before)
	}
	if _, err := c.Edit(t.Context(), "ela", n, domain.Edit{Colors: color}); !errors.Is(err, domain.ErrNoChange) {
		t.Errorf("same value again: %v", err)
	}
	if _, err := c.Edit(t.Context(), "ela", n, domain.Edit{AddPhotos: []string{"z"}}); !errors.Is(err, domain.ErrPhotoNotFound) {
		t.Errorf("unknown photo: %v", err)
	}
}

func TestSearch(t *testing.T) {
	c := newCloset(t)
	add(t, c, domain.Piece{Name: "Tricô", Type: "Blusa", Colors: []string{"Azul-marinho"}, Weathers: []string{"Meia estação", "Frio"}, Occasions: []string{"Home office"}})
	add(t, c, domain.Piece{Name: "Regata", Type: "Blusa", Colors: []string{"Preto"}, Weathers: []string{"Calor"}, Brand: "Fiveblu"})
	for want, f := range map[string]domain.Filter{
		"Tricô":        {Weather: "meia-estacao"},
		"Regata":       {Text: "BLUSA fiveblu"},
		"Tricô,Regata": {Type: "blusa"},
		"":             {Color: "azul", Weather: "calor"},
	} {
		if got := names(t, c, f); got != want {
			t.Errorf("%+v = %q, want %q", f, got, want)
		}
	}
}

func TestLimits(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	for _, tc := range []struct {
		p    domain.Piece
		want error
	}{
		{domain.Piece{Name: " \n"}, domain.ErrNoName},
		{domain.Piece{Name: "x", Photos: strings.Split("abcdefghijk", "")}, domain.ErrTooManyPhotos},
		{domain.Piece{Name: "x", Colors: strings.Split("abcdefghijklmnopqrstu", "")}, domain.ErrTooManyNames},
		{domain.Piece{Name: "x", Photos: []string{"z"}}, domain.ErrPhotoNotFound},
		{domain.Piece{Name: "x", Layer: 4}, domain.ErrBadLayer},
		{domain.Piece{Name: "x", Warmth: 31}, domain.ErrBadWarmth},
		{domain.Piece{Name: "x", Warmth: -1}, domain.ErrBadWarmth},
	} {
		if _, err := c.Add(ctx, "ela", tc.p); !errors.Is(err, tc.want) {
			t.Errorf("err = %v, want %v", err, tc.want)
		}
	}
	add(t, c, domain.Piece{Name: "x", Photos: strings.Split("abcdefghij", "")})
	if h, _ := c.History(ctx, 0, 9); len(h) != 1 {
		t.Errorf("refused pieces left history behind: %d entries", len(h))
	}
}

func TestEmptyListClears(t *testing.T) {
	c := newCloset(t)
	n := add(t, c, domain.Piece{Name: "Saia", Weathers: []string{"Calor", "Frio"}}).After.ID
	if ch, err := c.Edit(t.Context(), "ela", n, domain.Edit{Weathers: []string{}}); err != nil || len(ch.After.Weathers) != 0 {
		t.Errorf("an empty list should clear the field: %+v, %v", ch.After, err)
	}
}

func TestDetails(t *testing.T) {
	c, yes := newCloset(t), true
	n := add(t, c, domain.Piece{Name: "Bota", Photos: []string{"a"}, Details: map[string]string{"Material": "couro", "Cano": "33 cm", "Vazio": ""}}).After.ID
	ch, err := c.Edit(t.Context(), "ela", n, domain.Edit{Official: &yes, Details: map[string]string{"MATERIAL": "PU", "cano": "", "Bico": "redondo"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"Material": "PU", "Bico": "redondo"}; !maps.Equal(ch.After.Details, want) || !ch.After.Official {
		t.Errorf("after edit: %+v", ch.After)
	}
	if want := map[string]string{"Material": "couro", "Cano": "33 cm"}; !maps.Equal(ch.Before.Details, want) {
		t.Errorf("history lost the old details: %v", ch.Before.Details)
	}
	if names(t, c, domain.Filter{Text: "bico redondo"}) != "Bota" {
		t.Error("details are not searchable")
	}
	many := map[string]string{}
	for i := range 21 {
		many[strconv.Itoa(i)] = "x"
	}
	if _, err := c.Edit(t.Context(), "ela", n, domain.Edit{Details: many}); !errors.Is(err, domain.ErrTooManyDetails) {
		t.Errorf("too many details: %v", err)
	}
	if back, err := c.Undo(t.Context(), "ela", ch.ID); err != nil || back.After.Official || len(back.After.Details) != 2 {
		t.Errorf("undo: %+v, %v", back.After, err)
	}
}
