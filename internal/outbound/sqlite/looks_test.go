package sqlite

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestLooks(t *testing.T) {
	path, ctx := filepath.Join(t.TempDir(), "closet.db"), t.Context()
	one := open(t, path)
	if err := one.CreateCloset(ctx, "dois", "Dois"); err != nil {
		t.Fatal(err)
	}
	two := closet{one.Store, 2}
	create(t, two, domain.Piece{Name: "Terno"})
	create(t, one, domain.Piece{Name: "Saia", Occasions: []string{"Festa", "Aula"}})
	create(t, one, domain.Piece{Name: "Bota"})

	saved, err := one.Looks(1).Create(ctx, domain.Look{Name: "A", Note: "n", Occasions: []string{"Festa", "Aula"}, Pieces: []int64{2, 1}})
	if err != nil || saved.ID != 1 {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	his, err := two.Looks(2).Create(ctx, domain.Look{Name: "B", Occasions: []string{}, Pieces: []int64{1}})
	if err != nil || his.ID != 1 {
		t.Fatalf("his = %+v, %v", his, err)
	}
	for _, bad := range []domain.Look{{Name: "x", Pieces: []int64{1, 9}}, {Name: "x", Pieces: []int64{1}, Occasions: []string{"Nada"}}} {
		if _, err := one.Looks(1).Create(ctx, bad); err == nil {
			t.Errorf("stored %+v", bad)
		}
	}
	edited := domain.Look{ID: 1, Name: "C", Occasions: []string{"Aula"}, Pieces: []int64{1, 2}, Removed: true}
	if err := one.Looks(1).Update(ctx, edited); err != nil {
		t.Fatal(err)
	}
	if err := one.Looks(1).Update(ctx, domain.Look{ID: 2, Name: "x"}); !errors.Is(err, domain.ErrLookNotFound) {
		t.Errorf("unknown look: %v", err)
	}
	if _, err := one.Looks(1).Get(ctx, 2); !errors.Is(err, domain.ErrLookNotFound) {
		t.Errorf("unknown look: %v", err)
	}
	one.Close()

	one = open(t, path)
	for _, tc := range []struct {
		closet  int64
		removed bool
		want    []domain.Look
	}{{1, false, []domain.Look{}}, {1, true, []domain.Look{edited}}, {2, false, []domain.Look{his}}} {
		if got, err := one.Looks(tc.closet).List(ctx, tc.removed); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("closet %d, removed %v = %+v, %v", tc.closet, tc.removed, got, err)
		}
	}
}
