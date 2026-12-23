package domain

import (
	"errors"
	"testing"
)

func TestUndo(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	n := add(t, c, Piece{Name: "Blazer", Colors: []string{"Azul"}}).After.ID
	edit := func(color string) Change {
		t.Helper()
		ch, err := c.Edit(ctx, "ela", n, Edit{Colors: []string{color}})
		if err != nil {
			t.Fatal(err)
		}
		return ch
	}
	undo := func(id int64) Change {
		t.Helper()
		ch, err := c.Undo(ctx, "ela", id)
		if err != nil {
			t.Fatal(err)
		}
		return ch
	}
	first, second := edit("Preto"), edit("Verde")

	if _, err := c.Undo(ctx, "ela", first.ID); !errors.Is(err, ErrConflict) {
		t.Errorf("undo under a newer change: %v", err)
	}
	if got := undo(second.ID).After.Colors[0]; got != "Preto" {
		t.Errorf("after undoing the second edit: %q", got)
	}
	if _, err := c.Undo(ctx, "ela", second.ID); !errors.Is(err, ErrConflict) {
		t.Errorf("undoing twice: %v", err)
	}
	back := undo(first.ID)
	if back.After.Colors[0] != "Azul" {
		t.Errorf("after undoing the first edit: %q", back.After.Colors)
	}
	if got := undo(back.ID).After.Colors[0]; got != "Preto" {
		t.Errorf("redo: %q", got)
	}

	removed, err := c.Remove(ctx, "ela", n)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(t, c, Filter{}) + "|" + names(t, c, Filter{Removed: true}); got != "|Blazer" {
		t.Errorf("after removal: %q", got)
	}
	if _, err := c.Remove(ctx, "ela", n); !errors.Is(err, ErrPieceNotFound) {
		t.Errorf("removing twice: %v", err)
	}
	undo(removed.ID)
	if got := names(t, c, Filter{}); got != "Blazer" {
		t.Errorf("after restoring: %q", got)
	}

	h, err := c.History(ctx, n, 20)
	if err != nil || len(h) != 8 || h[0].Action != Undid || h[7].Action != Added || h[7].Who != "ela" {
		t.Errorf("history: %v, %d entries: %+v", err, len(h), h)
	}

	other := add(t, c, Piece{Name: "Lenço"})
	if undo(other.ID); names(t, c, Filter{}) != "Blazer" {
		t.Error("undoing a creation should remove the piece")
	}
	if _, err := c.Undo(ctx, "ela", 9999); !errors.Is(err, ErrChangeNotFound) {
		t.Errorf("unknown change: %v", err)
	}
}
