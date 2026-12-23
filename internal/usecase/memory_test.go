package usecase

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type memory struct {
	pieces  []domain.Piece
	changes []domain.Change
	photos  map[string][]byte
	names   map[domain.Kind][]string
}

func (m *memory) CategoryNames(context.Context) (map[domain.Kind][]string, error) {
	return m.names, nil
}

func (m *memory) Groups(context.Context) ([]domain.Group, error) {
	return []domain.Group{{Name: "Casacos"}, {Name: "Calçados"}}, nil
}

func (m *memory) AddCategory(_ context.Context, c domain.Category) error {
	m.names[c.Kind] = append(m.names[c.Kind], c.Name)
	return nil
}

func (m *memory) RemoveUnusedCategory(_ context.Context, kind domain.Kind, name string) error {
	m.names[kind] = slices.DeleteFunc(m.names[kind], func(n string) bool { return n == name })
	return nil
}

func (m *memory) List(_ context.Context, removed bool) (out []domain.Piece, _ error) {
	for _, p := range m.pieces {
		if p.Removed == removed {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *memory) record(c domain.Change) (domain.Change, error) {
	c.ID = int64(len(m.changes) + 1)
	m.changes = append(m.changes, c)
	return c, nil
}

func (m *memory) Create(_ context.Context, c domain.Change) (domain.Change, error) {
	c.After.ID = int64(len(m.pieces) + 1)
	m.pieces = append(m.pieces, c.After)
	return m.record(c)
}

func (m *memory) Update(_ context.Context, n int64, decide func(domain.Piece) (domain.Change, error)) (domain.Change, error) {
	if n < 1 || n > int64(len(m.pieces)) {
		return domain.Change{}, domain.ErrPieceNotFound
	}
	c, err := decide(m.pieces[n-1])
	if err != nil {
		return domain.Change{}, err
	}
	m.pieces[n-1] = c.After
	return m.record(c)
}

func (m *memory) Latest(_ context.Context, n int64, limit int) (out []domain.Change, _ error) {
	for _, c := range slices.Backward(m.changes) {
		if (n == 0 || c.After.ID == n) && len(out) < limit {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *memory) Find(_ context.Context, id int64) (domain.Change, error) {
	if id < 1 || id > int64(len(m.changes)) {
		return domain.Change{}, domain.ErrChangeNotFound
	}
	return m.changes[id-1], nil
}

func (m *memory) Save(id string, raw []byte) error { m.photos[id] = raw; return nil }

func (m *memory) Load(id string) ([]byte, error) { return m.photos[id], m.Check(id) }

func (m *memory) OldestFirst() ([]string, error) { return slices.Sorted(maps.Keys(m.photos)), nil }

func (m *memory) PhotosEverUsed(context.Context) (out []string, _ error) {
	for _, c := range m.changes {
		out = append(out, c.After.Photos...)
	}
	return out, nil
}

func (m *memory) Check(id string) error {
	if _, ok := m.photos[id]; !ok {
		return domain.ErrPhotoNotFound
	}
	return nil
}

func newCloset(t *testing.T) *Closet {
	t.Helper()
	m := &memory{photos: map[string][]byte{}, names: map[domain.Kind][]string{
		domain.Types: {"Blusa"}, domain.Brands: {"X", "Fiveblu"}, domain.Colors: {"Azul", "Preto", "Verde", "Azul-marinho"},
		domain.Weathers: {"Calor", "Frio", "Meia estação"}, domain.Occasions: {"Home office"},
	}}
	c := &Closet{pieces: m, changes: m, photos: m, categories: m}
	for _, id := range strings.Split("abcdefghijk", "") {
		if err := c.SavePhoto(id, nil); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func add(t *testing.T, c *Closet, p domain.Piece) domain.Change {
	t.Helper()
	ch, err := c.Add(t.Context(), "ela", p)
	if err != nil {
		t.Fatal(err)
	}
	return ch
}

func names(t *testing.T, c *Closet, f domain.Filter) string {
	t.Helper()
	ps, err := c.Search(t.Context(), f)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, ",")
}
