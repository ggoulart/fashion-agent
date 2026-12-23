package sqlite

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestUpgradeKeepsThePieces(t *testing.T) {
	for name, tc := range map[string]struct {
		kind string
		ok   bool
	}{"known type": {"Bota", true}, "type without a group": {"Capa", false}} {
		path := filepath.Join(t.TempDir(), "closet.db")
		s := open(t, path)
		create(t, s, domain.Piece{Name: "Peça", Type: tc.kind})
		old := `PRAGMA defer_foreign_keys = ON;
			CREATE TEMP TABLE kept AS SELECT id, name FROM types;
			DROP TABLE types; DROP TABLE groups;
			CREATE TABLE types (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
			INSERT INTO types SELECT id, name FROM kept;
			PRAGMA user_version = 7;`
		if _, err := s.db.Exec("BEGIN;" + old + "COMMIT;"); err != nil {
			t.Fatal(err)
		}
		s.Close()

		up, err := Open(path)
		if !tc.ok {
			if err == nil || !strings.Contains(err.Error(), "NOT NULL") {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		defer up.Close()
		ps, err := up.Pieces(1).List(t.Context(), false)
		if err != nil || len(ps) != 1 || ps[0].Type != tc.kind {
			t.Errorf("%s: %+v, %v", name, ps, err)
		}
		if groups, err := up.Groups(t.Context()); err != nil || len(groups) != 8 || strings.Join(groups[6].Types, " ") != "Bota" {
			t.Errorf("%s: groups %+v, %v", name, groups, err)
		}
	}
}
