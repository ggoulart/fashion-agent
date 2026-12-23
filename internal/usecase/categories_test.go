package usecase

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestOnlyKnownCategoriesAreAccepted(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	id := add(t, c, domain.Piece{Name: "Regata", Type: "Blusa", Colors: []string{"Preto", "Preto"}}).After.ID
	other := "Terno"
	for name, err := range map[string]error{
		"type":     second(c.Add(ctx, "ela", domain.Piece{Name: "x", Type: "Terno"})),
		"brand":    second(c.Add(ctx, "ela", domain.Piece{Name: "x", Brand: "fiveblu"})),
		"color":    second(c.Add(ctx, "ela", domain.Piece{Name: "x", Colors: []string{"Preto", "Roxo"}})),
		"weather":  second(c.Edit(ctx, "ela", id, domain.Edit{Weathers: []string{"calor"}})),
		"occasion": second(c.Edit(ctx, "ela", id, domain.Edit{Occasions: []string{"Praia"}})),
		"edit":     second(c.Edit(ctx, "ela", id, domain.Edit{Type: &other})),
	} {
		var msg domain.UserError
		if !errors.As(err, &msg) || !strings.Contains(string(msg), "Nomes aceitos: ") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if h, _ := c.History(ctx, 0, 9); len(h) != 1 {
		t.Errorf("a refused category changed something: %d entries", len(h))
	}
}

func second(_ domain.Change, err error) error { return err }

func TestCreateCategory(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Types, Name: "Terno", Group: "Casacos"}); err != nil {
		t.Fatal(err)
	}
	add(t, c, domain.Piece{Name: "Azul", Type: "Terno"})
	if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Brands, Name: "FIVEBLU"}); err == nil || !strings.Contains(err.Error(), `"Fiveblu"`) {
		t.Errorf("another spelling: %v", err)
	}
	if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Weathers, Name: "Morno"}); !errors.Is(err, domain.ErrFixedWeathers) {
		t.Errorf("weather: %v", err)
	}
	if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Colors, Name: ""}); !errors.Is(err, domain.ErrNoCategory) {
		t.Errorf("no name: %v", err)
	}
	for _, group := range []string{"", "Meias"} {
		if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Types, Name: "Capa", Group: group}); err == nil || !strings.Contains(err.Error(), "Casacos, Calçados") {
			t.Errorf("group %q: %v", group, err)
		}
	}
	if all, _ := c.Categories(ctx); !slices.Equal(all[domain.Types], []string{"Blusa", "Terno"}) || len(all[domain.Weathers]) != 3 {
		t.Errorf("categories = %v", all)
	}
}

func TestRemoveCategory(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	id := add(t, c, domain.Piece{Name: "Regata", Brand: "X"}).After.ID
	other := "Fiveblu"
	edited, err := c.Edit(ctx, "ela", id, domain.Edit{Brand: &other})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.RemoveCategory(ctx, domain.Brands, "x"); err == nil || !strings.Contains(err.Error(), "Nomes aceitos: X, Fiveblu") {
		t.Errorf("another spelling: %v", err)
	}
	if err := c.RemoveCategory(ctx, domain.Weathers, "Calor"); !errors.Is(err, domain.ErrFixedWeathers) {
		t.Errorf("weather: %v", err)
	}
	if err := c.RemoveCategory(ctx, domain.Brands, "X"); err != nil {
		t.Fatal(err)
	}
	var msg domain.UserError
	if _, err := c.Undo(ctx, "ela", edited.ID); !errors.As(err, &msg) || !strings.Contains(string(msg), `"X"`) {
		t.Errorf("undo back to a removed brand: %v", err)
	}
	if err := c.CreateCategory(ctx, domain.Category{Kind: domain.Brands, Name: "X"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Undo(ctx, "ela", edited.ID); err != nil {
		t.Errorf("undo after creating the brand again: %v", err)
	}
}
