package domain

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// memory is a Pieces and Photos that forgets everything at the end.
type memory struct {
	pieces  []Piece // piece n is at n-1
	changes []Change
	photos  map[string][]byte
}

func (m *memory) List(_ context.Context, removed bool) (out []Piece, _ error) {
	for _, p := range m.pieces {
		if p.Removed == removed {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *memory) record(c Change) (Change, error) {
	c.ID = int64(len(m.changes) + 1)
	m.changes = append(m.changes, c)
	return c, nil
}

func (m *memory) Create(_ context.Context, c Change) (Change, error) {
	c.After.N = int64(len(m.pieces) + 1)
	m.pieces = append(m.pieces, c.After)
	return m.record(c)
}

func (m *memory) Update(_ context.Context, n int64, decide func(Piece) (Change, error)) (Change, error) {
	if n < 1 || n > int64(len(m.pieces)) {
		return Change{}, ErrPieceNotFound
	}
	c, err := decide(m.pieces[n-1])
	if err != nil {
		return Change{}, err
	}
	m.pieces[n-1] = c.After
	return m.record(c)
}

func (m *memory) History(_ context.Context, n int64, limit int) (out []Change, _ error) {
	for _, c := range slices.Backward(m.changes) {
		if (n == 0 || c.After.N == n) && len(out) < limit {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *memory) FindChange(_ context.Context, id int64) (Change, error) {
	if id < 1 || id > int64(len(m.changes)) {
		return Change{}, ErrChangeNotFound
	}
	return m.changes[id-1], nil
}

func (m *memory) Save(id string, raw []byte) error { m.photos[id] = raw; return nil }

func (m *memory) Load(id string) ([]byte, error) { return m.photos[id], m.Check(id) }

func (m *memory) Check(id string) error {
	if _, ok := m.photos[id]; !ok {
		return ErrPhotoNotFound
	}
	return nil
}

// newCloset has the photos "a" to "k".
func newCloset(t *testing.T) *Closet {
	t.Helper()
	m := &memory{photos: map[string][]byte{}}
	c := NewCloset(m, m)
	for _, id := range strings.Split("abcdefghijk", "") {
		if err := c.SavePhoto(id, nil); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func add(t *testing.T, c *Closet, p Piece) Change {
	t.Helper()
	ch, err := c.Add(t.Context(), "ela", p)
	if err != nil {
		t.Fatal(err)
	}
	return ch
}

func names(t *testing.T, c *Closet, f Filter) string {
	t.Helper()
	ps, err := c.Search(t.Context(), f)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, ",")
}

func TestEditChangesOnlyWhatWasGiven(t *testing.T) {
	c := newCloset(t)
	n := add(t, c, Piece{Name: "  Calça\n reta ", Color: "azul", Brand: "X", Photos: []string{"a", "a", "b"}}).After.N
	color, brand := "preto", ""
	ch, err := c.Edit(t.Context(), "ela", n, Edit{Color: &color, Brand: &brand, AddPhotos: []string{"c"}, RemovePhotos: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	p := ch.After
	if p.Name != "Calça reta" || p.Color != "preto" || p.Brand != "" || strings.Join(p.Photos, "") != "bc" {
		t.Errorf("after edit: %+v", p)
	}
	if ch.Before.Color != "azul" || strings.Join(ch.Before.Photos, "") != "ab" {
		t.Errorf("history lost the old values: %+v", ch.Before)
	}
	if _, err := c.Edit(t.Context(), "ela", n, Edit{Color: &color}); !errors.Is(err, ErrNoChange) {
		t.Errorf("same value again: %v", err)
	}
	if _, err := c.Edit(t.Context(), "ela", n, Edit{AddPhotos: []string{"z"}}); !errors.Is(err, ErrPhotoNotFound) {
		t.Errorf("unknown photo: %v", err)
	}
}

func TestUndo(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	n := add(t, c, Piece{Name: "Blazer", Color: "azul"}).After.N
	edit := func(color string) Change {
		t.Helper()
		ch, err := c.Edit(ctx, "ela", n, Edit{Color: &color})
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
	first, second := edit("preto"), edit("verde")

	if _, err := c.Undo(ctx, "ela", first.ID); !errors.Is(err, ErrConflict) {
		t.Errorf("undo under a newer change: %v", err)
	}
	if got := undo(second.ID).After.Color; got != "preto" {
		t.Errorf("after undoing the second edit: %q", got)
	}
	if _, err := c.Undo(ctx, "ela", second.ID); !errors.Is(err, ErrConflict) {
		t.Errorf("undoing twice: %v", err)
	}
	back := undo(first.ID) // walking further back works
	if back.After.Color != "azul" {
		t.Errorf("after undoing the first edit: %q", back.After.Color)
	}
	if got := undo(back.ID).After.Color; got != "preto" { // and so does redo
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

	h, err := c.History(ctx, n, 0)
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

func TestSearch(t *testing.T) {
	c := newCloset(t)
	add(t, c, Piece{Name: "Tricô", Type: "Blusa", Color: "Azul-marinho", Weather: "Meia estação, frio", Occasion: "Home office, básico"})
	add(t, c, Piece{Name: "Regata", Type: "Blusa", Color: "Preto", Weather: "Calor", Brand: "Fiveblu"})
	for want, f := range map[string]Filter{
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
		p    Piece
		want error
	}{
		{Piece{Name: " \n"}, ErrNoName},
		{Piece{Name: strings.Repeat("ã", 201)}, ErrTextTooLong},
		{Piece{Name: "x", Photos: strings.Split("abcdefghijk", "")}, ErrTooManyPhotos},
		{Piece{Name: "x", Photos: []string{"z"}}, ErrPhotoNotFound},
	} {
		if _, err := c.Add(ctx, "ela", tc.p); !errors.Is(err, tc.want) {
			t.Errorf("err = %v, want %v", err, tc.want)
		}
	}
	add(t, c, Piece{Name: strings.Repeat("ã", 200)})
	if h, _ := c.History(ctx, 0, 0); len(h) != 1 {
		t.Errorf("refused pieces left history behind: %d entries", len(h))
	}
}

func TestLink(t *testing.T) {
	c := newCloset(t)
	good, label, empty := "https://loja.example/saia?cor=preto#p", "Loja · €20", ""
	n := add(t, c, Piece{Name: "Saia", Link: " " + good + " ", LinkText: label}).After.N
	if ps, _ := c.Search(t.Context(), Filter{Text: "loja"}); len(ps) != 1 || ps[0].Link != good || ps[0].LinkText != label {
		t.Errorf("stored %+v", ps)
	}
	for _, bad := range []string{"javascript:alert(1)", "loja.example/saia", "https://", "//loja.example", "https://a.example/" + strings.Repeat("x", maxLink)} {
		if _, err := c.Edit(t.Context(), "ela", n, Edit{Link: &bad}); !errors.Is(err, ErrBadLink) {
			t.Errorf("link %.30q: err = %v", bad, err)
		}
	}
	ch, err := c.Edit(t.Context(), "ela", n, Edit{Link: &empty})
	if err != nil || ch.After.Link != "" || ch.After.LinkText != "" {
		t.Errorf("clearing the link: %+v, %v", ch.After, err)
	}
}
