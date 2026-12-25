package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeSplitsTheShirts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	want, err := s.Groups(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM types; DELETE FROM groups;
		INSERT INTO groups VALUES (1, 'Blusas e camisas', 'Roupas'), (2, 'Vestidos', 'Roupas'), (3, 'Saias e shorts', 'Roupas'),
			(4, 'Calças', 'Roupas'), (5, 'Casacos', 'Roupas'), (6, 'Meias', 'Roupas'), (7, 'Tênis', 'Calçados'), (8, 'Botas', 'Calçados'),
			(9, 'Sapatos e saltos', 'Calçados'), (10, 'Sandálias e chinelos', 'Calçados'), (11, 'Bolsas', 'Acessórios'),
			(12, 'Bonés e gorros', 'Acessórios'), (13, 'Relógios', 'Acessórios'), (14, 'Óculos', 'Acessórios'),
			(15, 'Cintos, cachecóis e luvas', 'Acessórios'), (16, 'Outros acessórios', 'Acessórios');
		INSERT INTO types (name, group_id) VALUES ('Camisa', 1), ('Vestido', 2), ('Calça', 4), ('Tênis', 7), ('Bota', 8), ('Anel', 16);
		INSERT INTO closets (id, slug, name) VALUES (101, 'fan', 'Fan'), (102, 'other', 'Other');
		INSERT INTO pieces (closet_id, number, name, type_id, doubt, link, link_text, official, removed)
			SELECT c.id, n.number, n.name, (SELECT id FROM types WHERE name = n.type), '', '', '', 0, 0
			FROM closets c, (SELECT 26 AS number, 'Camisa estampada' AS name, 'Camisa' AS type
				UNION ALL SELECT 49, 'Camisa do Inter 2003 nº 9', 'Camisa' UNION ALL SELECT 65, 'Camisa social', 'Camisa'
				UNION ALL SELECT 79, 'Camisa da França', 'Camisa' UNION ALL SELECT 80, 'Bota', 'Bota'
				UNION ALL SELECT 83, 'Regata', 'Camisa' UNION ALL SELECT 91, 'Beisebol', 'Camisa' UNION ALL SELECT 92, 'Nova', 'Camisa') n
			WHERE c.id IN (101, 102);
		UPDATE pieces SET name = 'Camisa branca' WHERE closet_id = 102 AND number = 49;
		PRAGMA user_version = 14`); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s = open(t, path)
	types := map[string][]string{"Blusas e camisas": {"Camisa", "Camiseta"},
		"Camisas de time": {"Camisa de beisebol", "Camisa de futebol", "Regata de basquete"},
		"Vestidos":        {"Vestido"}, "Calças": {"Calça"}, "Tênis": {"Tênis"}, "Botas": {"Bota"}, "Outros acessórios": {"Anel"}}
	for i, g := range want {
		if want[i].Types = types[g.Name]; want[i].Types == nil {
			want[i].Types = []string{}
		}
	}
	if got, err := s.Groups(t.Context()); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("groups = %+v, %v\nwant %+v", got, err, want)
	}
	pieceTypes := func(closet int64) map[int64]string {
		rows, err := s.db.Query("SELECT p.number, t.name FROM pieces p JOIN types t ON t.id = p.type_id WHERE p.closet_id = ?", closet)
		pieces, err := collect(rows, err, func(r scanner) (p domain.Piece, err error) { return p, r.Scan(&p.ID, &p.Type) })
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]string{}
		for _, p := range pieces {
			out[p.ID] = p.Type
		}
		return out
	}
	if got, want := pieceTypes(101), (map[int64]string{26: "Camisa", 49: "Camisa de futebol", 65: "Camisa", 79: "Camisa de futebol",
		80: "Bota", 83: "Regata de basquete", 91: "Camisa de beisebol", 92: "Camisa"}); !reflect.DeepEqual(got, want) {
		t.Errorf("fan's types = %v, want %v", got, want)
	}
	if got, want := pieceTypes(102), (map[int64]string{26: "Camisa", 49: "Camisa", 65: "Camisa", 79: "Camisa",
		80: "Bota", 83: "Camisa", 91: "Camisa", 92: "Camisa"}); !reflect.DeepEqual(got, want) {
		t.Errorf("other's types = %v, want %v", got, want)
	}
}
