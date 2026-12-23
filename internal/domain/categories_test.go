package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestOnlyKnownCategoriesAreAccepted(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	id := add(t, c, Piece{Name: "Regata", Type: "Blusa", Colors: []string{"Preto", "Preto"}}).After.ID
	other := "Terno"
	for name, err := range map[string]error{
		"type":     second(c.Add(ctx, "ela", Piece{Name: "x", Type: "Terno"})),
		"brand":    second(c.Add(ctx, "ela", Piece{Name: "x", Brand: "fiveblu"})),
		"color":    second(c.Add(ctx, "ela", Piece{Name: "x", Colors: []string{"Preto", "Roxo"}})),
		"weather":  second(c.Edit(ctx, "ela", id, Edit{Weathers: []string{"calor"}})),
		"occasion": second(c.Edit(ctx, "ela", id, Edit{Occasions: []string{"Praia"}})),
		"edit":     second(c.Edit(ctx, "ela", id, Edit{Type: &other})),
	} {
		var msg UserError
		if !errors.As(err, &msg) || !strings.Contains(string(msg), "Nomes aceitos: ") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if h, _ := c.History(ctx, 0, 9); len(h) != 1 {
		t.Errorf("a refused category changed something: %d entries", len(h))
	}
}

func second(_ Change, err error) error { return err }

func TestCreateCategory(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	if err := c.CreateCategory(ctx, Types, "Terno"); err != nil {
		t.Fatal(err)
	}
	add(t, c, Piece{Name: "Azul", Type: "Terno"})
	if err := c.CreateCategory(ctx, Brands, "FIVEBLU"); err == nil || !strings.Contains(err.Error(), `"Fiveblu"`) {
		t.Errorf("another spelling: %v", err)
	}
	if err := c.CreateCategory(ctx, Weathers, "Morno"); !errors.Is(err, ErrFixedWeathers) {
		t.Errorf("weather: %v", err)
	}
	if err := c.CreateCategory(ctx, Colors, ""); !errors.Is(err, ErrNoCategory) {
		t.Errorf("no name: %v", err)
	}
	if all, _ := c.Categories(ctx); !slices.Equal(all[Types], []string{"Blusa", "Terno"}) || len(all[Weathers]) != 3 {
		t.Errorf("categories = %v", all)
	}
}

func TestRemoveCategory(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	id := add(t, c, Piece{Name: "Regata", Brand: "X"}).After.ID
	other := "Fiveblu"
	edited, err := c.Edit(ctx, "ela", id, Edit{Brand: &other})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.RemoveCategory(ctx, Brands, "x"); err == nil || !strings.Contains(err.Error(), "Nomes aceitos: X, Fiveblu") {
		t.Errorf("another spelling: %v", err)
	}
	if err := c.RemoveCategory(ctx, Weathers, "Calor"); !errors.Is(err, ErrFixedWeathers) {
		t.Errorf("weather: %v", err)
	}
	if err := c.RemoveCategory(ctx, Brands, "X"); err != nil {
		t.Fatal(err)
	}
	var msg UserError
	if _, err := c.Undo(ctx, "ela", edited.ID); !errors.As(err, &msg) || !strings.Contains(string(msg), `"X"`) {
		t.Errorf("undo back to a removed brand: %v", err)
	}
	if err := c.CreateCategory(ctx, Brands, "X"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Undo(ctx, "ela", edited.ID); err != nil {
		t.Errorf("undo after creating the brand again: %v", err)
	}
}

func TestParseKind(t *testing.T) {
	for in, want := range map[string]Kind{"ocasiao": Occasions, "Ocasião": Occasions, "cor": Colors} {
		if got, err := ParseKind(in); got != want || err != nil {
			t.Errorf("%s = %q, %v", in, got, err)
		}
	}
	if _, err := ParseKind("tamanho"); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("unknown kind: %v", err)
	}
}
