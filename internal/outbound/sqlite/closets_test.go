package sqlite

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestClosetsDontMix(t *testing.T) {
	one := open(t, filepath.Join(t.TempDir(), "closet.db"))
	if err := one.CreateCloset(t.Context(), "dois", "Dois"); err != nil {
		t.Fatal(err)
	}
	two := closet{one.Store, 2}
	create(t, one, domain.Piece{Name: "Saia", Type: "Saia", Colors: []string{"Preto"}, Photos: []string{"a"}})
	hers := create(t, one, domain.Piece{Name: "Bota", Type: "Bota"})
	his := create(t, two, domain.Piece{Name: "Terno", Type: "Terno", Colors: []string{"Preto"}, Photos: []string{"b"}})
	if his.After.ID != 1 || hers.After.ID != 2 || his.After.Colors[0] != "Preto" {
		t.Errorf("numbers %d and %d, color %v", his.After.ID, hers.After.ID, his.After.Colors)
	}

	rename := func(p domain.Piece) (domain.Change, error) {
		after := p
		after.Name = "Paletó"
		return domain.Change{Who: "ele", Action: domain.Edited, Before: &p, After: after}, nil
	}
	if c, err := two.Update(t.Context(), 1, rename); err != nil || c.Before.Name != "Terno" || !reflect.DeepEqual(c.After.Photos, []string{"b"}) {
		t.Errorf("update = %+v, %v", c, err)
	}
	if _, err := two.Update(t.Context(), 2, rename); !errors.Is(err, domain.ErrPieceNotFound) {
		t.Errorf("reached a piece of the other closet: %v", err)
	}
	if _, err := two.Changes(two.id).Find(t.Context(), hers.ID); !errors.Is(err, domain.ErrChangeNotFound) {
		t.Errorf("reached a change of the other closet: %v", err)
	}
	for c, want := range map[closet][]int{one: {2, 2, 1}, two: {1, 2, 2}} {
		pieces, err1 := c.List(t.Context(), false)
		all, err2 := c.Changes(c.id).Latest(t.Context(), 0, 10)
		first, err3 := c.Changes(c.id).Latest(t.Context(), 1, 10)
		if got := []int{len(pieces), len(all), len(first)}; !reflect.DeepEqual(got, want) || errors.Join(err1, err2, err3) != nil {
			t.Errorf("closet %d has %v, want %v (%v)", c.id, got, want, errors.Join(err1, err2, err3))
		}
	}
	if _, err := one.Update(t.Context(), 2, func(p domain.Piece) (domain.Change, error) {
		after := p
		after.Removed = true
		return domain.Change{Who: "ela", Action: domain.Removed, Before: &p, After: after}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if all, err := one.Closets(t.Context()); err != nil || len(all) != 2 || all[0].Pieces != 1 || all[1].Pieces != 1 {
		t.Errorf("closets = %+v, %v", all, err)
	}
	if _, err := two.Update(t.Context(), 1, func(p domain.Piece) (domain.Change, error) {
		after := p
		after.Photos = []string{"c"}
		return domain.Change{Who: "ele", Action: domain.Edited, Before: &p, After: after}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if used, err := two.Changes(two.id).PhotosEverUsed(t.Context()); err != nil || !reflect.DeepEqual(used, []string{"b", "c"}) {
		t.Errorf("photos ever used = %v, %v", used, err)
	}
	if ps, _ := one.List(t.Context(), false); ps[0].Name != "Saia" {
		t.Errorf("the other closet's piece changed: %+v", ps[0])
	}
}

func TestUsers(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "closet.db")), t.Context()
	if err := s.CreateCloset(ctx, "um", "Outro"); err == nil {
		t.Error("two closets at one address")
	}
	if err := errors.Join(s.CreateCloset(ctx, "dois", "Dois"), s.Assign(ctx, "a@x.y", "um"), s.Assign(ctx, "a@x.y", "dois"), s.RenameCloset(ctx, "dois", "tres", "Três"), s.SetTshirtTemp(ctx, "tres", 17)); err != nil {
		t.Fatal(err)
	}
	if i, err := s.ClosetOf(ctx, "a@x.y"); err != nil || i != (domain.Info{ID: 2, Slug: "tres", Name: "Três", TshirtTemp: 17}) {
		t.Errorf("closet = %+v, %v", i, err)
	}
	if i, err := s.ClosetAt(ctx, "tres"); err != nil || i.ID != 2 {
		t.Errorf("closet at its address = %+v, %v", i, err)
	}
	if _, err := s.ClosetAt(ctx, "dois"); !errors.Is(err, domain.ErrNoCloset) {
		t.Errorf("old address: %v", err)
	}
	if _, err := s.ClosetOf(ctx, "b@x.y"); !errors.Is(err, domain.ErrNoCloset) {
		t.Errorf("unknown user: %v", err)
	}
	if s.Assign(ctx, "a@x.y", "nada") == nil || s.RenameCloset(ctx, "nada", "x", "X") == nil || s.SetTshirtTemp(ctx, "nada", 17) == nil {
		t.Error("accepted a closet that doesn't exist")
	}
}
