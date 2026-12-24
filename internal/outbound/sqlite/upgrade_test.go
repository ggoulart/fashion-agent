package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeSplitsTheShoes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	want, err := s.Groups(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM types; DELETE FROM groups;
		INSERT INTO groups VALUES (1, 'Blusas e camisas', 'Roupas'), (2, 'Vestidos', 'Roupas'), (3, 'Saias e shorts', 'Roupas'),
			(4, 'Calças', 'Roupas'), (5, 'Casacos', 'Roupas'), (6, 'Meias', 'Roupas'), (7, 'Calçados', 'Calçados'), (8, 'Bolsas', 'Acessórios'),
			(9, 'Bonés e gorros', 'Acessórios'), (10, 'Relógios', 'Acessórios'), (11, 'Óculos', 'Acessórios'),
			(12, 'Cintos, cachecóis e luvas', 'Acessórios'), (13, 'Outros acessórios', 'Acessórios');
		INSERT INTO types (name, group_id) VALUES ('Blusa', 1), ('Tênis', 7), ('Bota', 7), ('Salto', 7), ('Chinelo', 7), ('Sapato social', 7),
			('Bolsa', 8), ('Gorro', 9), ('Relógio', 10), ('Óculos', 11), ('Cinto', 12), ('Anel', 13)`); err != nil {
		t.Fatal(err)
	}
	coat := create(t, s, domain.Piece{Name: "Blusa", Type: "Blusa", Layer: 3, Warmth: 10}).After
	boots := create(t, s, domain.Piece{Name: "Bota", Type: "Bota"}).After
	if _, err := s.db.Exec("PRAGMA user_version = 13"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = open(t, path)
	types := map[string][]string{"Blusas e camisas": {"Blusa"}, "Tênis": {"Tênis"}, "Botas": {"Bota"}, "Sapatos e saltos": {"Salto", "Sapato", "Sapato social"},
		"Sandálias e chinelos": {"Chinelo", "Sandália"}, "Bolsas": {"Bolsa"}, "Bonés e gorros": {"Gorro"}, "Relógios": {"Relógio"}, "Óculos": {"Óculos"},
		"Cintos, cachecóis e luvas": {"Cinto"}, "Outros acessórios": {"Anel"}}
	for i, g := range want {
		if want[i].Types = types[g.Name]; want[i].Types == nil {
			want[i].Types = []string{}
		}
	}
	if got, err := s.Groups(t.Context()); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("groups = %+v, %v\nwant %+v", got, err, want)
	}
	if ps, err := s.List(t.Context(), false); err != nil || !reflect.DeepEqual(ps, []domain.Piece{coat, boots}) {
		t.Errorf("pieces = %+v, %v", ps, err)
	}
}
