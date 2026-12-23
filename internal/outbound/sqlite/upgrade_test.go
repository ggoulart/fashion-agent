package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeSplitsTheAccessories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	want, err := s.Groups(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DELETE FROM groups WHERE id > 8; UPDATE groups SET name = 'Acessórios' WHERE id = 8; PRAGMA user_version = 8"); err != nil {
		t.Fatal(err)
	}
	for kind, group := range map[string]string{"Bota": "Calçados", "Bolsa": "Acessórios", "Óculos": "Acessórios", "Colar": "Acessórios"} {
		if err := s.AddCategory(t.Context(), domain.Category{Kind: domain.Types, Name: kind, Group: group}); err != nil {
			t.Fatal(err)
		}
	}
	create(t, s, domain.Piece{Name: "Peça", Type: "Óculos"})
	s.Close()

	s = open(t, path)
	for i, kind := range map[int]string{6: "Bota", 7: "Bolsa", 10: "Óculos", 12: "Colar"} {
		want[i].Types = []string{kind}
	}
	if got, err := s.Groups(t.Context()); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("groups = %+v, %v", got, err)
	}
	if ps, err := s.List(t.Context(), false); err != nil || len(ps) != 1 || ps[0].Type != "Óculos" {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
}
