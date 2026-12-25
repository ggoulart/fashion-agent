package usecase

import (
	"context"
	"reflect"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func (c *Closet) Search(ctx context.Context, f domain.Filter) ([]domain.Piece, error) {
	all, err := c.pieces.List(ctx, f.Removed)
	if err != nil {
		return nil, err
	}
	return f.Apply(all), nil
}

func (c *Closet) Add(ctx context.Context, who string, p domain.Piece) (domain.Change, error) {
	p.ID, p.Removed = 0, false
	p, err := p.Validated()
	if err != nil {
		return domain.Change{}, err
	}
	if err := c.photosExist(p.Photos); err != nil {
		return domain.Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return domain.Change{}, err
	}
	if err := p.CheckCategories(known); err != nil {
		return domain.Change{}, err
	}
	return c.pieces.Create(ctx, domain.NewChange(who, domain.Added, nil, p))
}

func (c *Closet) Edit(ctx context.Context, who string, id int64, e domain.Edit) (domain.Change, error) {
	if err := c.photosExist(slices.Concat(e.Photos, e.AddPhotos)); err != nil {
		return domain.Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return domain.Change{}, err
	}
	return c.update(ctx, who, domain.Edited, id, func(p domain.Piece) (domain.Piece, error) {
		p, err := p.With(e).Validated()
		if err != nil {
			return p, err
		}
		return p, p.CheckCategories(known)
	})
}

func (c *Closet) Remove(ctx context.Context, who string, id int64) (domain.Change, error) {
	return c.update(ctx, who, domain.Removed, id, func(p domain.Piece) (domain.Piece, error) { p.Removed = true; return p, nil })
}

func (c *Closet) update(ctx context.Context, who string, a domain.Action, id int64, f func(domain.Piece) (domain.Piece, error)) (domain.Change, error) {
	return c.pieces.Update(ctx, id, func(before domain.Piece) (domain.Change, error) {
		if before.Removed {
			return domain.Change{}, domain.ErrPieceNotFound
		}
		after, err := f(before)
		if err != nil {
			return domain.Change{}, err
		}
		if reflect.DeepEqual(before, after) {
			return domain.Change{}, domain.ErrNoChange
		}
		return domain.NewChange(who, a, &before, after), nil
	})
}
