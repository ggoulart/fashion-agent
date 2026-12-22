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

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func create(t *testing.T, s *Store, p domain.Piece) domain.Change {
	t.Helper()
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
	added := create(t, s, domain.Piece{Name: "'); DROP TABLE pieces; --", Type: "t", Color: "c", Weather: "w",
		Occasion: "o", Brand: "b", Doubt: "d", Link: "https://loja.example/x", LinkText: "Loja", Photos: []string{"x", "y"}})
	edited, err := s.Update(t.Context(), added.After.N, func(p domain.Piece) (domain.Change, error) {
		if !reflect.DeepEqual(p, added.After) {
			t.Errorf("current piece = %+v, want %+v", p, added.After)
		}
		after := p
		after.Name, after.Photos, after.Removed = "Saia", []string{}, true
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
		0:                 {other, edited, added},
		added.After.N:     {edited, added},
		added.After.N + 9: {},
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
	n := create(t, s, domain.Piece{Name: "Saia"}).After.N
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

func TestVersion1IsMigratedKeepingItsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	const old = `{"n":1,"name":"Saia","type":"","color":"","weather":"","occasion":"","brand":"","doubt":"","photos":["x"],"removed":false}`
	if _, err := raw.Exec(migrations[0] + `
		INSERT INTO pieces VALUES (1,'Saia','','','','','','','["x"]',0);
		INSERT INTO changes VALUES (1,1,'2026-12-22T00:00:00Z','ela','adicionou',NULL,'` + old + `');
		PRAGMA user_version = 1;`); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	want := domain.Piece{N: 1, Name: "Saia", Photos: []string{"x"}}
	for range 2 { // the second time there is nothing left to migrate
		s := open(t, path)
		ps, err := s.List(t.Context(), false)
		if err != nil || !reflect.DeepEqual(ps, []domain.Piece{want}) {
			t.Fatalf("pieces = %+v, %v", ps, err)
		}
		// Undo compares these two, so the old history must read the same.
		if c, err := s.FindChange(t.Context(), 1); err != nil || !reflect.DeepEqual(c.After, want) {
			t.Fatalf("change = %+v, %v", c, err)
		}
		s.Close()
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
	n := create(t, s, domain.Piece{Name: "Meia"}).After.N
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
