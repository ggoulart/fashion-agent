package sqlite

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestWears(t *testing.T) {
	ctx := t.Context()
	one := open(t, filepath.Join(t.TempDir(), "closet.db"))
	if err := one.CreateCloset(ctx, "dois", "Dois"); err != nil {
		t.Fatal(err)
	}
	two := closet{one.Store, 2}
	create(t, two, domain.Piece{Name: "Terno"})
	create(t, one, domain.Piece{Name: "Saia"})
	create(t, one, domain.Piece{Name: "Bota"})
	create(t, one, domain.Piece{Name: "Blusa"})
	if _, err := one.Looks(1).Create(ctx, domain.Look{Name: "A", Pieces: []int64{1, 2}}); err != nil {
		t.Fatal(err)
	}
	for _, w := range []domain.Wear{
		{Day: "2026-12-24", Look: 1, Pieces: []int64{1, 2}},
		{Day: "2026-12-24", Pieces: []int64{1}},
		{Day: "2026-12-20", Look: 1, Pieces: []int64{1, 3}},
		{Day: "2026-12-10", Pieces: []int64{1}},
	} {
		if err := one.Wears(1).Record(ctx, w); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []domain.Wear{{Day: "2026-12-24", Pieces: []int64{3, 9}}, {Day: "2026-02-30", Pieces: []int64{3}}, {Day: "2026-12-24", Look: 9, Pieces: []int64{3}}} {
		if err := one.Wears(1).Record(ctx, bad); err == nil {
			t.Errorf("stored %+v", bad)
		}
	}
	check := func(id int64, want domain.Usages) {
		t.Helper()
		if got, err := one.Wears(id).Usages(ctx); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("closet %d = %+v, %v; want %+v", id, got, err, want)
		}
	}
	type usages = map[int64]domain.Usage
	check(1, domain.Usages{Pieces: usages{1: {Days: 3, Last: "2026-12-24"}, 2: {Days: 1, Last: "2026-12-24"}, 3: {Days: 1, Last: "2026-12-20"}}, Looks: usages{1: {Days: 2, Last: "2026-12-24"}}})
	check(2, domain.Usages{Pieces: usages{}, Looks: usages{}})

	if err := two.Wears(2).Forget(ctx, "2026-12-24", []int64{1}); !errors.Is(err, domain.ErrNotWorn) {
		t.Errorf("forgot in the other closet: %v", err)
	}
	if err := one.Wears(1).Forget(ctx, "2026-12-24", []int64{1, 2}); err != nil {
		t.Fatal(err)
	}
	check(1, domain.Usages{Pieces: usages{1: {Days: 2, Last: "2026-12-20"}, 3: {Days: 1, Last: "2026-12-20"}}, Looks: usages{1: {Days: 1, Last: "2026-12-20"}}})
}
