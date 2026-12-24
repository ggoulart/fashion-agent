package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type looks struct {
	*Store
	closetID int64
}

var _ usecase.Looks = looks{}

func (s *Store) Looks(closetID int64) usecase.Looks { return looks{s, closetID} }

const selectLooks = `SELECT l.number, l.name, l.note,
		(SELECT json_group_array(o.name ORDER BY k.position) FROM look_occasions k JOIN occasions o ON o.id = k.occasion_id WHERE k.look_id = l.id),
		(SELECT json_group_array(p.number ORDER BY k.position) FROM look_pieces k JOIN pieces p ON p.id = k.piece_id WHERE k.look_id = l.id),
		l.removed FROM looks l WHERE l.closet_id = ?`

func (s looks) List(ctx context.Context, removed bool) ([]domain.Look, error) {
	rows, err := s.db.QueryContext(ctx, selectLooks+" AND l.removed = ? ORDER BY l.number DESC", s.closetID, removed)
	return collect(rows, err, scanLook)
}

func (s looks) Get(ctx context.Context, number int64) (domain.Look, error) {
	l, err := scanLook(s.db.QueryRowContext(ctx, selectLooks+" AND l.number = ?", s.closetID, number))
	if errors.Is(err, sql.ErrNoRows) {
		return l, domain.ErrLookNotFound
	}
	return l, err
}

func (s looks) Create(ctx context.Context, l domain.Look) (domain.Look, error) {
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, `INSERT INTO looks (closet_id, number, name, note, removed)
			VALUES (?1, (SELECT coalesce(max(number), 0) + 1 FROM looks WHERE closet_id = ?1), ?2, ?3, ?4) RETURNING id, number`,
			s.closetID, l.Name, l.Note, l.Removed).Scan(&id, &l.ID); err != nil {
			return err
		}
		return s.saveLinks(ctx, tx, id, l)
	})
	return l, err
}

func (s looks) Update(ctx context.Context, l domain.Look) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "UPDATE looks SET name=?, note=?, removed=? WHERE closet_id=? AND number=? RETURNING id",
			l.Name, l.Note, l.Removed, s.closetID, l.ID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrLookNotFound
		} else if err != nil {
			return err
		}
		return s.saveLinks(ctx, tx, id, l)
	})
}

func (s looks) saveLinks(ctx context.Context, tx *sql.Tx, id int64, l domain.Look) error {
	for _, table := range []string{"look_pieces", "look_occasions"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE look_id = ?", id); err != nil {
			return err
		}
	}
	for i, number := range l.Pieces {
		if _, err := tx.ExecContext(ctx, "INSERT INTO look_pieces (look_id, piece_id, position) VALUES (?, (SELECT id FROM pieces WHERE closet_id = ? AND number = ?), ?)",
			id, s.closetID, number, i); err != nil {
			return err
		}
	}
	for i, name := range l.Occasions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO look_occasions (look_id, occasion_id, position) VALUES (?, (SELECT id FROM occasions WHERE name = ?), ?)",
			id, name, i); err != nil {
			return err
		}
	}
	return nil
}

func scanLook(r scanner) (l domain.Look, err error) {
	var occasions, pieces string
	if err = r.Scan(&l.ID, &l.Name, &l.Note, &occasions, &pieces, &l.Removed); err != nil {
		return l, err
	}
	return l, errors.Join(json.Unmarshal([]byte(occasions), &l.Occasions), json.Unmarshal([]byte(pieces), &l.Pieces))
}
