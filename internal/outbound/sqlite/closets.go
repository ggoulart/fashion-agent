package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

var _ usecase.Directory = (*Store)(nil)

func (s *Store) Closets(ctx context.Context) ([]domain.Summary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, slug, name, coalesce(tshirt_temp, 0),
		(SELECT count(*) FROM pieces p WHERE p.closet_id = c.id AND NOT p.removed) FROM closets c ORDER BY id`)
	return collect(rows, err, func(r scanner) (c domain.Summary, err error) {
		return c, r.Scan(&c.ID, &c.Slug, &c.Name, &c.TshirtTemp, &c.Pieces)
	})
}

func (s *Store) ClosetAt(ctx context.Context, slug string) (domain.Info, error) {
	return s.findCloset(ctx, "SELECT id, slug, name, coalesce(tshirt_temp, 0) FROM closets WHERE slug = ?", slug)
}

func (s *Store) ClosetOf(ctx context.Context, email string) (domain.Info, error) {
	return s.findCloset(ctx, "SELECT c.id, c.slug, c.name, coalesce(c.tshirt_temp, 0) FROM closets c JOIN users u ON u.closet_id = c.id WHERE u.email = ?", email)
}

func (s *Store) findCloset(ctx context.Context, query, arg string) (i domain.Info, err error) {
	err = s.db.QueryRowContext(ctx, query, arg).Scan(&i.ID, &i.Slug, &i.Name, &i.TshirtTemp)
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

func (s *Store) SetTshirtTemp(ctx context.Context, slug string, degrees int64) error {
	return found(s.db.ExecContext(ctx, "UPDATE closets SET tshirt_temp = ? WHERE slug = ?", degrees, slug))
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
