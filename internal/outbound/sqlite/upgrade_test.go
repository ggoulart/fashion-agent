package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeAddsWears(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	coat := create(t, s, domain.Piece{Name: "Casaco", Type: "Agasalho", Layer: 3, Warmth: 10}).After
	boots := create(t, s, domain.Piece{Name: "Bota", Type: "Bota"}).After
	look, err := s.Looks(1).Create(t.Context(), domain.Look{Name: "x", Occasions: []string{}, Pieces: []int64{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFamily(t.Context(), "um", "Casa"); err != nil {
		t.Fatal(err)
	}
	before, err := s.ClosetAt(t.Context(), "um")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DROP TABLE wears; PRAGMA user_version = 12"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = open(t, path)
	if i, err := s.ClosetAt(t.Context(), "um"); err != nil || i != before {
		t.Errorf("closet = %+v, %v", i, err)
	}
	if ps, err := s.List(t.Context(), false); err != nil || !reflect.DeepEqual(ps, []domain.Piece{coat, boots}) {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
	if got, err := s.Looks(1).List(t.Context(), false); err != nil || !reflect.DeepEqual(got, []domain.Look{look}) {
		t.Errorf("looks = %+v, %v", got, err)
	}
	if err := s.Wears(1).Record(t.Context(), domain.Wear{Day: "2026-12-24", Look: 1, Pieces: []int64{1}}); err != nil {
		t.Error(err)
	}
}
