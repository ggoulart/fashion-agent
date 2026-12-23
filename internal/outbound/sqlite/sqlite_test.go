package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

// open returns the first closet of the database, creating it if needed.
func open(t *testing.T, path string) closet {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if all, err := s.Closets(t.Context()); err != nil {
		t.Fatal(err)
	} else if len(all) == 0 {
		if err := s.CreateCloset(t.Context(), "um", "Um"); err != nil {
			t.Fatal(err)
		}
	}
	return closet{s, 1}
}

func create(t *testing.T, s closet, p domain.Piece) domain.Change {
	t.Helper()
	if p.Details == nil {
		p.Details = map[string]string{}
	}
	if p.Photos == nil {
		p.Photos = []string{}
	}
	c, err := s.Create(t.Context(), domain.Change{When: time.Unix(1e9, 0).UTC(), Who: "ela", Action: domain.Added, After: p})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestEverythingSurvivesReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	added := create(t, s, domain.Piece{Name: "'); DROP TABLE pieces; --", Type: "t", Colors: []string{"c", "a"}, Weathers: []string{"w"},
		Occasions: []string{"o", "b"}, Brand: "b", Doubt: "d", Link: "https://loja.example/x", LinkText: "Loja", PriceCents: 3150,
		Details: map[string]string{"Material": "lã", "Cano": "33"}, Official: true, Photos: []string{"x", "y"}})
	edited, err := s.Update(t.Context(), added.After.ID, func(p domain.Piece) (domain.Change, error) {
		if !reflect.DeepEqual(p, added.After) {
			t.Errorf("current piece = %+v, want %+v", p, added.After)
		}
		after := p
		after.Name, after.Photos, after.Removed, after.PriceCents = "Saia", []string{}, true, 0
		after.Details = map[string]string{"Material": "seda"}
		return domain.Change{When: added.When, Who: "ele", Action: domain.Edited, Before: &p, After: after}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	other := create(t, s, domain.Piece{Name: "Meia"})
	s.Close()

	s = open(t, path)
	for removed, want := range map[bool]domain.Piece{true: edited.After, false: other.After} {
		if got, err := s.List(t.Context(), removed); err != nil || !reflect.DeepEqual(got, []domain.Piece{want}) {
			t.Errorf("List(%v) = %+v, %v", removed, got, err)
		}
	}
	for n, want := range map[int64][]domain.Change{
		0:                  {other, edited, added},
		added.After.ID:     {edited, added},
		added.After.ID + 9: {},
	} {
		if got, err := s.History(t.Context(), n, 10); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("History(%d) = %+v, %v", n, got, err)
		}
	}
	if got, _ := s.History(t.Context(), 0, 1); len(got) != 1 {
		t.Errorf("limit ignored: %d entries", len(got))
	}
	if got, err := s.FindChange(t.Context(), edited.ID); err != nil || !reflect.DeepEqual(got, edited) {
		t.Errorf("FindChange = %+v, %v", got, err)
	}
	if _, err := s.FindChange(t.Context(), 999); !errors.Is(err, domain.ErrChangeNotFound) {
		t.Errorf("unknown change: %v", err)
	}
}

func TestRefusedUpdateChangesNothing(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "closet.db"))
	n := create(t, s, domain.Piece{Name: "Saia"}).After.ID
	no := errors.New("no")
	refuse := func(p domain.Piece) (domain.Change, error) {
		p.Name = "X"
		return domain.Change{After: p}, no
	}
	if _, err := s.Update(t.Context(), n, refuse); !errors.Is(err, no) {
		t.Errorf("err = %v", err)
	}
	if _, err := s.Update(t.Context(), n+1, refuse); !errors.Is(err, domain.ErrPieceNotFound) {
		t.Errorf("unknown piece: %v", err)
	}
	ps, _ := s.List(t.Context(), false)
	h, _ := s.History(t.Context(), 0, 10)
	if len(ps) != 1 || ps[0].Name != "Saia" || len(h) != 1 {
		t.Errorf("pieces %+v, history %+v", ps, h)
	}
}

func TestTextColumnsBecomeCategories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	raw.SetMaxOpenConns(1)
	tx, err := raw.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:2] {
		if err := m(t.Context(), tx); err != nil {
			t.Fatal(err)
		}
	}
	// The history has a version 1 entry, still without the link.
	if _, err := tx.Exec(`
		INSERT INTO pieces VALUES (7,'Saia','saia','Preto e branco','Calor, meia estação','Fashion, dia a dia','Zara','d','["y","x"]',0,'https://a.example','A');
		INSERT INTO pieces VALUES (9,'Meia','','','','','','','[]',1,'','');
		INSERT INTO changes VALUES (1,7,'2026-12-22T00:00:00Z','ela','adicionou',NULL,
			'{"n":7,"name":"Saia","type":"saia","color":"Preto","weather":"","occasion":"dia a dia","brand":"ZARA","doubt":"","photos":[],"removed":false}');
		INSERT INTO changes VALUES (2,7,'2026-12-22T00:00:01Z','ela','editou',
			'{"n":7,"name":"Saia","type":"saia","color":"Preto","weather":"","occasion":"dia a dia","brand":"ZARA","doubt":"","photos":[],"removed":false}',
			'{"n":7,"name":"Saia","type":"saia","color":"Preto e branco","weather":"Calor, meia estação","occasion":"Fashion, dia a dia","brand":"Zara","doubt":"d","link":"https://a.example","link_text":"A","photos":["y","x"],"removed":false}');
		PRAGMA user_version = 2;`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	first := domain.Piece{ID: 7, Name: "Saia", Type: "saia", Colors: []string{"Preto"}, Weathers: []string{},
		Occasions: []string{"Dia a dia"}, Brand: "Zara", Details: map[string]string{}, Photos: []string{}}
	now := domain.Piece{ID: 7, Name: "Saia", Type: "saia", Colors: []string{"Preto", "Branco"}, Weathers: []string{"Calor", "Meia estação"},
		Occasions: []string{"Fashion", "Dia a dia"}, Brand: "Zara", Doubt: "d", Link: "https://a.example", LinkText: "A", Details: map[string]string{}, Photos: []string{"y", "x"}}
	for range 2 { // the second time there is nothing left to migrate
		s := open(t, path)
		if ps, err := s.List(t.Context(), false); err != nil || !reflect.DeepEqual(ps, []domain.Piece{now}) {
			t.Fatalf("pieces = %+v, %v", ps, err)
		}
		if ps, err := s.List(t.Context(), true); err != nil || len(ps) != 1 || ps[0].ID != 9 {
			t.Fatalf("removed pieces = %+v, %v", ps, err)
		}
		// Undo compares the history with the piece, so both must read the same.
		c, err := s.FindChange(t.Context(), 2)
		if err != nil || !reflect.DeepEqual(c.After, now) || !reflect.DeepEqual(*c.Before, first) {
			t.Fatalf("change = %+v, %v", c, err)
		}
		s.Close()
	}
	s := open(t, path)
	if n := create(t, s, domain.Piece{Name: "Nova"}).After.ID; n != 10 {
		t.Errorf("next piece is %d, want 10", n)
	}
}

func TestPriceLeavesTheLinkText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	raw.SetMaxOpenConns(1)
	tx, err := raw.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:4] {
		if err := m(t.Context(), tx); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]domain.Piece{
		"Top na Loja · €22,99":             {LinkText: "Top na Loja", PriceCents: 2299},
		"Vestido · €43 (antes €72)":        {LinkText: "Vestido", PriceCents: 4300},
		"A · B · €31,05 (preço cheio €42)": {LinkText: "A · B", PriceCents: 3105},
		"Loja":              {LinkText: "Loja"},
		"Loja · €20 ou €30": {LinkText: "Loja · €20 ou €30"}, // unclear, so left alone
		"":                  {},
	}
	for text := range want {
		if _, err := tx.Exec("INSERT INTO pieces (name, doubt, removed, link_text) VALUES (?1, '', 0, ?1)", text); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(`INSERT INTO changes (n, at, who, action, before, after) VALUES (last_insert_rowid(), '2026-12-22T00:00:00Z', 'ela', 'editou',
			json_object('n', last_insert_rowid(), 'name', ?1),
			json_object('n', last_insert_rowid(), 'name', ?1, 'colors', json('[]'), 'weathers', json('[]'), 'occasions', json('[]'), 'photos', json('[]'), 'link_text', ?1))`, text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.Exec("PRAGMA user_version = 4"); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(tx.Commit(), raw.Close()); err != nil {
		t.Fatal(err)
	}

	s := open(t, path)
	pieces, err := s.List(t.Context(), false)
	if err != nil || len(pieces) != len(want) {
		t.Fatalf("%d pieces, %v", len(pieces), err)
	}
	for _, p := range pieces {
		if w := want[p.Name]; p.LinkText != w.LinkText || p.PriceCents != w.PriceCents {
			t.Errorf("%q became %q, %d", p.Name, p.LinkText, p.PriceCents)
		}
		// Undo compares the history with the piece, so both must read the same.
		if h, err := s.History(t.Context(), p.ID, 1); err != nil || !reflect.DeepEqual(h[0].After, p) || h[0].Before.PriceCents != 0 {
			t.Errorf("history of %q = %+v, %v", p.Name, h, err)
		}
	}
	var unknown int
	if err := s.db.QueryRow("SELECT count(*) FROM pieces WHERE price_cents IS NULL").Scan(&unknown); err != nil || unknown != 3 {
		t.Errorf("%d pieces without a price, want 3 (%v)", unknown, err)
	}
	var old int
	if err := s.db.QueryRow(`SELECT (SELECT count(*) FROM changes WHERE before ->> 'n' IS NOT NULL OR after ->> 'n' IS NOT NULL)
		+ (SELECT count(*) FROM pragma_foreign_key_check)
		+ (SELECT count(*) FROM pragma_table_list t JOIN pragma_table_info(t.name) c WHERE t.schema = 'main' AND c.name = 'n')`).Scan(&old); err != nil || old != 0 {
		t.Errorf("%d places still use n or point nowhere (%v)", old, err)
	}
}

func TestCategoriesKeepOneSpelling(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "closet.db"))
	create(t, s, domain.Piece{Name: "Saia", Type: "Saia", Colors: []string{"Preto"}, Brand: "Adidas"})
	got := create(t, s, domain.Piece{Name: "Outra", Type: "SAIA", Colors: []string{"branco", "preto"}, Brand: "adidas"}).After
	if got.Type != "Saia" || got.Brand != "Adidas" || !reflect.DeepEqual(got.Colors, []string{"branco", "Preto"}) {
		t.Errorf("stored %+v", got)
	}
	_, err := s.Update(t.Context(), got.ID, func(p domain.Piece) (domain.Change, error) {
		after := p
		after.Brand = "ADIDAS"
		return domain.Change{Action: domain.Edited, Before: &p, After: after}, nil
	})
	if !errors.Is(err, domain.ErrNoChange) {
		t.Errorf("another spelling of the same brand: %v", err)
	}
	if h, _ := s.History(t.Context(), 0, 10); len(h) != 2 {
		t.Errorf("history has %d entries", len(h))
	}
}

func TestNewerDatabaseIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s, err := Open(path); err == nil {
		s.Close()
		t.Error("opened a database from a newer version")
	}
}

func TestConcurrentUpdatesAreNotLost(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "closet.db"))
	n := create(t, s, domain.Piece{Name: "Meia"}).After.ID
	var wg sync.WaitGroup
	for _, id := range strings.Split("abcdefghij", "") {
		wg.Go(func() {
			_, err := s.Update(t.Context(), n, func(p domain.Piece) (domain.Change, error) {
				p.Photos = append(p.Photos, id)
				return domain.Change{Action: domain.Edited, After: p}, nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	ps, err := s.List(t.Context(), false)
	if err != nil || len(ps) != 1 || len(ps[0].Photos) != 10 {
		t.Errorf("lost updates: %v %v", ps, err)
	}
}
