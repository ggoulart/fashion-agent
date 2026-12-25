package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type refs struct {
	typeID, brandID             any
	colors, weathers, occasions []int64
}

var tables = map[domain.Kind]string{
	domain.Types: "types", domain.Brands: "brands", domain.Colors: "colors", domain.Weathers: "weathers", domain.Occasions: "occasions",
}

var uses = map[domain.Kind]string{
	domain.Types:     "SELECT 1 FROM pieces WHERE type_id = c.id",
	domain.Brands:    "SELECT 1 FROM pieces WHERE brand_id = c.id",
	domain.Colors:    "SELECT 1 FROM piece_colors WHERE color_id = c.id",
	domain.Weathers:  "SELECT 1 FROM piece_weathers WHERE weather_id = c.id",
	domain.Occasions: "SELECT 1 FROM piece_occasions WHERE occasion_id = c.id UNION ALL SELECT 1 FROM look_occasions WHERE occasion_id = c.id",
}

func (s *Store) CategoryNames(ctx context.Context) (map[domain.Kind][]string, error) {
	out := map[domain.Kind][]string{}
	for kind, table := range tables {
		rows, err := s.db.QueryContext(ctx, "SELECT name FROM "+table)
		names, err := collect(rows, err, func(r scanner) (name string, err error) { return name, r.Scan(&name) })
		if err != nil {
			return nil, err
		}
		slices.SortFunc(names, domain.CompareNames)
		out[kind] = names
	}
	return out, nil
}

func (s *Store) Groups(ctx context.Context) ([]domain.Group, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT g.name, g.tab, (SELECT json_group_array(t.name ORDER BY t.id) FROM types t WHERE t.group_id = g.id)
		FROM groups g ORDER BY g.id`)
	return collect(rows, err, func(r scanner) (g domain.Group, err error) {
		var types string
		if err := r.Scan(&g.Name, &g.Tab, &types); err != nil {
			return g, err
		}
		err = json.Unmarshal([]byte(types), &g.Types)
		slices.SortFunc(g.Types, domain.CompareNames)
		return g, err
	})
}

func (s *Store) AddCategory(ctx context.Context, c domain.Category) error {
	if c.Kind == domain.Types {
		_, err := s.db.ExecContext(ctx, "INSERT INTO types (name, group_id) VALUES (?, (SELECT id FROM groups WHERE name = ?))", c.Name, c.Group)
		return err
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO "+tables[c.Kind]+" (name) VALUES (?)", c.Name)
	return err
}

func (s *Store) RemoveUnusedCategory(ctx context.Context, kind domain.Kind, name string) error {
	r, err := s.db.ExecContext(ctx, "DELETE FROM "+tables[kind]+" AS c WHERE name = ? AND NOT EXISTS ("+uses[kind]+")", name)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return domain.ErrCategoryInUse
}

func resolve(ctx context.Context, tx *sql.Tx, p domain.Piece) (r refs, err error) {
	find := func(kind domain.Kind, name string) (id int64) {
		if err == nil {
			err = tx.QueryRowContext(ctx, "SELECT id FROM "+tables[kind]+" WHERE name = ?", name).Scan(&id)
			if err != nil {
				err = fmt.Errorf("%s %q: %w", kind, name, err)
			}
		}
		return id
	}
	if p.Type != "" {
		r.typeID = find(domain.Types, p.Type)
	}
	if p.Brand != "" {
		r.brandID = find(domain.Brands, p.Brand)
	}
	for _, name := range p.Colors {
		r.colors = append(r.colors, find(domain.Colors, name))
	}
	for _, name := range p.Weathers {
		r.weathers = append(r.weathers, find(domain.Weathers, name))
	}
	for _, name := range p.Occasions {
		r.occasions = append(r.occasions, find(domain.Occasions, name))
	}
	return r, err
}

func saveLists(ctx context.Context, tx *sql.Tx, pieceID int64, r refs, photos []string) error {
	for _, l := range []struct {
		table, column string
		ids           []any
	}{
		{"piece_colors", "color_id", anys(r.colors)},
		{"piece_weathers", "weather_id", anys(r.weathers)},
		{"piece_occasions", "occasion_id", anys(r.occasions)},
		{"photos", "id", anys(photos)},
	} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+l.table+" WHERE piece_id = ?", pieceID); err != nil {
			return err
		}
		for i, id := range l.ids {
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+l.table+" (piece_id, "+l.column+", position) VALUES (?,?,?)", pieceID, id, i); err != nil {
				return err
			}
		}
	}
	return nil
}

func saveDetails(ctx context.Context, tx *sql.Tx, pieceID int64, details map[string]string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM piece_details WHERE piece_id = ?", pieceID); err != nil {
		return err
	}
	for label, value := range details {
		if _, err := tx.ExecContext(ctx, "INSERT INTO piece_details (piece_id, label, value) VALUES (?,?,?)", pieceID, label, value); err != nil {
			return err
		}
	}
	return nil
}

func anys[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}
