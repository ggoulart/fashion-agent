package sqlite

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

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
	for _, list := range []*[]string{&p.Colors, &p.Weathers, &p.Occasions, &p.Photos} {
		if *list == nil {
			*list = []string{}
		}
	}
	known, err := s.CategoryNames(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for kind, names := range map[domain.Kind][]string{domain.Types: {p.Type}, domain.Brands: {p.Brand}, domain.Colors: p.Colors, domain.Weathers: p.Weathers, domain.Occasions: p.Occasions} {
		for _, name := range names {
			if name != "" && !slices.Contains(known[kind], name) {
				if err := s.AddCategory(t.Context(), domain.Category{Kind: kind, Name: name, Group: "Casacos"}); err != nil {
					t.Fatal(err)
				}
			}
		}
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
		Occasions: []string{"o", "b"}, Brand: "b", Doubt: "d", Link: "https://loja.example/x", LinkText: "Loja", PriceCents: 3150, Layer: 3, Warmth: 10,
		Details: map[string]string{"Material": "lã", "Cano": "33"}, Official: true, Photos: []string{"x", "y"}})
	edited, err := s.Update(t.Context(), added.After.ID, func(p domain.Piece) (domain.Change, error) {
		if !reflect.DeepEqual(p, added.After) {
			t.Errorf("current piece = %+v, want %+v", p, added.After)
		}
		after := p
		after.Name, after.Photos, after.Removed, after.PriceCents = "Saia", []string{}, true, 0
		after.Layer, after.Warmth = 2, 0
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
		if got, err := s.Changes(s.id).Latest(t.Context(), n, 10); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("History(%d) = %+v, %v", n, got, err)
		}
	}
	if got, _ := s.Changes(s.id).Latest(t.Context(), 0, 1); len(got) != 1 {
		t.Errorf("limit ignored: %d entries", len(got))
	}
	if got, err := s.Changes(s.id).Find(t.Context(), edited.ID); err != nil || !reflect.DeepEqual(got, edited) {
		t.Errorf("FindChange = %+v, %v", got, err)
	}
	if _, err := s.Changes(s.id).Find(t.Context(), 999); !errors.Is(err, domain.ErrChangeNotFound) {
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
	h, _ := s.Changes(s.id).Latest(t.Context(), 0, 10)
	if len(ps) != 1 || ps[0].Name != "Saia" || len(h) != 1 {
		t.Errorf("pieces %+v, history %+v", ps, h)
	}
}

func TestCategories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closet.db")
	s := open(t, path)
	if err := errors.Join(s.AddCategory(t.Context(), domain.Category{Kind: domain.Colors, Name: "Preto", Group: "Casacos"}), s.AddCategory(t.Context(), domain.Category{Kind: domain.Colors, Name: "Ébano", Group: "Casacos"})); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCategory(t.Context(), domain.Category{Kind: domain.Colors, Name: "Preto", Group: "Casacos"}); err == nil {
		t.Error("the same color twice")
	}
	s.Close()
	s = open(t, path)
	all, err := s.CategoryNames(t.Context())
	if err != nil || !reflect.DeepEqual(all[domain.Colors], []string{"Ébano", "Preto"}) || len(all[domain.Weathers]) != 4 || len(all[domain.Types]) != 0 {
		t.Errorf("categories = %v, %v", all, err)
	}
	if _, err := s.Create(t.Context(), domain.Change{After: domain.Piece{Name: "x", Colors: []string{"Roxo"}}}); err == nil {
		t.Error("stored a piece with an unknown color")
	}
	if ps, _ := s.List(t.Context(), false); len(ps) != 0 {
		t.Error("the refused piece was stored")
	}
}

func TestOnlyUnusedCategoriesAreRemoved(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "closet.db")), t.Context()
	used := map[domain.Kind]string{domain.Types: "Saia", domain.Brands: "Zara", domain.Colors: "Preto", domain.Weathers: "Calor", domain.Occasions: "Formal"}
	create(t, s, domain.Piece{Name: "Saia", Type: "Saia", Brand: "Zara", Colors: []string{"Preto"}, Weathers: []string{"Calor"}, Occasions: []string{"Formal"}, Removed: true})
	for kind, name := range used {
		if err := s.RemoveUnusedCategory(ctx, kind, name); !errors.Is(err, domain.ErrCategoryInUse) {
			t.Errorf("%s in use: %v", kind, err)
		}
		if err := errors.Join(s.AddCategory(ctx, domain.Category{Kind: kind, Name: "Engano", Group: "Casacos"}), s.RemoveUnusedCategory(ctx, kind, "Engano")); err != nil {
			t.Errorf("%s not in use: %v", kind, err)
		}
	}
	all, err := s.CategoryNames(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for kind, names := range all {
		if !slices.Contains(names, used[kind]) || slices.Contains(names, "Engano") {
			t.Errorf("%s = %v", kind, names)
		}
	}
}

func TestOtherSchemaVersionsAreRefused(t *testing.T) {
	for _, version := range []int{schemaVersion - 2, schemaVersion + 1} {
		path := filepath.Join(t.TempDir(), "closet.db")
		s := open(t, path)
		if _, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
			t.Fatal(err)
		}
		s.Close()
		if s, err := Open(path); err == nil {
			s.Close()
			t.Errorf("opened a database with schema version %d", version)
		}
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
