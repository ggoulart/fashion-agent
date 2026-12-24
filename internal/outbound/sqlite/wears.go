package sqlite

import (
	"context"
	"database/sql"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type wears struct {
	*Store
	closetID int64
}

var _ usecase.Wears = wears{}

func (s *Store) Wears(closetID int64) usecase.Wears { return wears{s, closetID} }

func (s wears) Record(ctx context.Context, w domain.Wear) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var look any
		if w.Look != 0 {
			var id int64
			if err := tx.QueryRowContext(ctx, "SELECT id FROM looks WHERE closet_id = ? AND number = ?", s.closetID, w.Look).Scan(&id); err != nil {
				return err
			}
			look = id
		}
		for _, number := range w.Pieces {
			if _, err := tx.ExecContext(ctx, `INSERT INTO wears (piece_id, day, look_id)
				VALUES ((SELECT id FROM pieces WHERE closet_id = ? AND number = ?), ?, ?)
				ON CONFLICT (piece_id, day) DO UPDATE SET look_id = coalesce(excluded.look_id, look_id)`, s.closetID, number, w.Day, look); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s wears) Forget(ctx context.Context, day string, pieces []int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var forgotten int64
		for _, number := range pieces {
			r, err := tx.ExecContext(ctx, "DELETE FROM wears WHERE day = ? AND piece_id = (SELECT id FROM pieces WHERE closet_id = ? AND number = ?)", day, s.closetID, number)
			if err != nil {
				return err
			}
			n, err := r.RowsAffected()
			if err != nil {
				return err
			}
			forgotten += n
		}
		if forgotten == 0 {
			return domain.ErrNotWorn
		}
		return nil
	})
}

func (s wears) Usages(ctx context.Context) (out domain.Usages, err error) {
	if out.Pieces, err = s.count(ctx, "SELECT p.number, count(*), max(w.day) FROM wears w JOIN pieces p ON p.id = w.piece_id WHERE p.closet_id = ? GROUP BY p.id"); err != nil {
		return out, err
	}
	out.Looks, err = s.count(ctx, "SELECT l.number, count(DISTINCT w.day), max(w.day) FROM wears w JOIN looks l ON l.id = w.look_id WHERE l.closet_id = ? GROUP BY l.id")
	return out, err
}

func (s wears) count(ctx context.Context, query string) (map[int64]domain.Usage, error) {
	type row struct {
		number int64
		usage  domain.Usage
	}
	rows, err := s.db.QueryContext(ctx, query, s.closetID)
	all, err := collect(rows, err, func(r scanner) (u row, err error) { return u, r.Scan(&u.number, &u.usage.Days, &u.usage.Last) })
	if err != nil {
		return nil, err
	}
	out := make(map[int64]domain.Usage, len(all))
	for _, r := range all {
		out[r.number] = r.usage
	}
	return out, nil
}
