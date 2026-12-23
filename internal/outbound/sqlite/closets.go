package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

var _ domain.Directory = (*Store)(nil)

const selectInfo = `SELECT c.id, c.slug, c.name, (SELECT count(*) FROM pieces p WHERE p.closet_id = c.id AND NOT p.removed) FROM closets c`

func (s *Store) Closets(ctx context.Context) ([]domain.Info, error) {
	rows, err := s.db.QueryContext(ctx, selectInfo+" ORDER BY c.id")
	return collect(rows, err, scanInfo)
}

func (s *Store) ClosetOf(ctx context.Context, email string) (domain.Info, error) {
	i, err := scanInfo(s.db.QueryRowContext(ctx, selectInfo+" JOIN users u ON u.closet_id = c.id WHERE u.email = ?", email))
	if errors.Is(err, sql.ErrNoRows) {
		return i, domain.ErrNoCloset
	}
	return i, err
}

func (s *Store) CreateCloset(ctx context.Context, slug, name string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO closets (slug, name) VALUES (?,?)", slug, name)
	return err
}

func (s *Store) RenameCloset(ctx context.Context, old, slug, name string) error {
	return found(s.db.ExecContext(ctx, "UPDATE closets SET slug = ?, name = ? WHERE slug = ?", slug, name, old))
}

func (s *Store) Assign(ctx context.Context, email, slug string) error {
	return found(s.db.ExecContext(ctx, `INSERT INTO users (email, closet_id) SELECT ?, id FROM closets WHERE slug = ?
		ON CONFLICT (email) DO UPDATE SET closet_id = excluded.closet_id`, email, slug))
}

func found(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, fmt.Errorf("no closet at that address"))
	}
	return nil
}

func scanInfo(r scanner) (i domain.Info, err error) {
	return i, r.Scan(&i.ID, &i.Slug, &i.Name, &i.Pieces)
}
