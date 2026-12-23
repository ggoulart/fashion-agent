package usecase

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func (c *Closet) History(ctx context.Context, id int64, limit int) ([]domain.Change, error) {
	return c.changes.Latest(ctx, id, limit)
}

func (c *Closet) Undo(ctx context.Context, who string, changeID int64) (domain.Change, error) {
	old, err := c.changes.Find(ctx, changeID)
	if err != nil {
		return domain.Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return domain.Change{}, err
	}
	return c.pieces.Update(ctx, old.After.ID, func(now domain.Piece) (domain.Change, error) {
		back, err := old.Revert(now)
		if err != nil {
			return domain.Change{}, err
		}
		return domain.NewChange(who, domain.Undid, &now, back), back.CheckCategories(known)
	})
}
