package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeAddsFamilies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	piece := create(t, s, domain.Piece{Name: "Casaco", Type: "Agasalho", Layer: 3, Warmth: 10}).After
	if err := s.Assign(t.Context(), "a@x.y", "um"); err != nil {
		t.Fatal(err)
	}
	before, err := s.ClosetOf(t.Context(), "a@x.y")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("ALTER TABLE closets DROP COLUMN family_id; DROP TABLE families; PRAGMA user_version = 10"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = open(t, path)
	if i, err := s.ClosetOf(t.Context(), "a@x.y"); err != nil || i != before {
		t.Errorf("closet = %+v, %v", i, err)
	}
	if ps, err := s.List(t.Context(), false); err != nil || !reflect.DeepEqual(ps, []domain.Piece{piece}) {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
	if err := s.SetFamily(t.Context(), "um", "Casa"); err != nil {
		t.Error(err)
	}
	if i, err := s.ClosetAt(t.Context(), "um"); err != nil || i.Family != "Casa" {
		t.Errorf("closet = %+v, %v", i, err)
	}
}
