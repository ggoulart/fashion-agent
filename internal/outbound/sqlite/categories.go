package sqlite

import (
	"context"
	"database/sql"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

// refs are the category rows a piece points to.
type refs struct {
	typeID, brandID             any // nil when empty
	colors, weathers, occasions []int64
}

// resolve finds the categories of p, creating the new ones, and rewrites p with
// the spelling already in use.
func resolve(ctx context.Context, tx *sql.Tx, p *domain.Piece) (r refs, err error) {
	for _, f := range []struct {
		table string
		name  *string
		id    *any
	}{{"types", &p.Type, &r.typeID}, {"brands", &p.Brand, &r.brandID}} {
		if *f.name == "" {
			continue
		}
		if *f.id, *f.name, err = category(ctx, tx, f.table, *f.name); err != nil {
			return r, err
		}
	}
	for _, f := range []struct {
		table string
		names *[]string
		ids   *[]int64
	}{{"colors", &p.Colors, &r.colors}, {"weathers", &p.Weathers, &r.weathers}, {"occasions", &p.Occasions, &r.occasions}} {
		names := make([]string, len(*f.names)) // a new one: the caller may still hold the old
		for i, name := range *f.names {
			id, name, err := category(ctx, tx, f.table, name)
			if err != nil {
				return r, err
			}
			names[i], *f.ids = name, append(*f.ids, id)
		}
		*f.names = names
	}
	return r, nil
}

func category(ctx context.Context, tx *sql.Tx, table, name string) (int64, string, error) {
	type row struct {
		id   int64
		name string
	}
	rows, err := tx.QueryContext(ctx, "SELECT id, name FROM "+table)
	all, err := collect(rows, err, func(s scanner) (r row, err error) { return r, s.Scan(&r.id, &r.name) })
	if err != nil {
		return 0, "", err
	}
	for _, r := range all {
		if domain.SameName(r.name, name) {
			return r.id, r.name, nil
		}
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO "+table+" (name) VALUES (?)", name)
	if err != nil {
		return 0, "", err
	}
	id, err := res.LastInsertId()
	return id, name, err
}

// saveLists replaces everything a piece has several of. owner is the column
// that points to the piece: a migration still uses its old name.
func saveLists(ctx context.Context, tx *sql.Tx, owner string, pieceID int64, r refs, photos []string) error {
	for _, l := range []struct {
		table, column string
		ids           []any
	}{
		{"piece_colors", "color_id", anys(r.colors)},
		{"piece_weathers", "weather_id", anys(r.weathers)},
		{"piece_occasions", "occasion_id", anys(r.occasions)},
		{"photos", "id", anys(photos)},
	} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+l.table+" WHERE "+owner+" = ?", pieceID); err != nil {
			return err
		}
		for i, id := range l.ids {
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+l.table+" ("+owner+", "+l.column+", position) VALUES (?,?,?)", pieceID, id, i); err != nil {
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
