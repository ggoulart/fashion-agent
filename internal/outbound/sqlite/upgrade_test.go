package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeAddsTheWarmth(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	old := create(t, s, domain.Piece{Name: "Casaco", Type: "Agasalho", PriceCents: 3150}).After
	if _, err := s.db.Exec(`ALTER TABLE closets DROP COLUMN tshirt_temp; ALTER TABLE pieces DROP COLUMN layer; ALTER TABLE pieces DROP COLUMN warmth;
		UPDATE changes SET after = json_remove(after, '$.layer', '$.warmth'); PRAGMA user_version = 9`); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = open(t, path)
	if ps, err := s.List(t.Context(), false); err != nil || !reflect.DeepEqual(ps, []domain.Piece{old}) {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
	if h, err := s.Changes(s.id).Latest(t.Context(), 0, 9); err != nil || len(h) != 1 || !reflect.DeepEqual(h[0].After, old) {
		t.Errorf("history = %+v, %v", h, err)
	}
	warm := create(t, s, domain.Piece{Name: "Fleece", Layer: 2, Warmth: 6}).After
	if ps, err := s.List(t.Context(), false); err != nil || len(ps) != 2 || !reflect.DeepEqual(ps[1], warm) {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
}
