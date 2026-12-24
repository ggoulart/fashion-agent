package usecase

import (
	"context"
	"reflect"
	"slices"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func (c *Closet) Looks(ctx context.Context, removed bool) ([]domain.Outfit, error) {
	all, err := c.looks.List(ctx, removed)
	if err != nil {
		return nil, err
	}
	return c.dress(ctx, all...)
}

func (c *Closet) SaveLook(ctx context.Context, l domain.Look) (domain.Outfit, error) {
	l.ID, l.Removed = 0, false
	l, err := c.checkLook(ctx, l, nil)
	if err != nil {
		return domain.Outfit{}, err
	}
	if l, err = c.looks.Create(ctx, l); err != nil {
		return domain.Outfit{}, err
	}
	return c.dressOne(ctx, l)
}

func (c *Closet) EditLook(ctx context.Context, id int64, e domain.LookEdit) (before, after domain.Outfit, err error) {
	old, err := c.looks.Get(ctx, id)
	if err != nil {
		return before, after, err
	}
	now, err := c.checkLook(ctx, old.With(e), old.Pieces)
	if err != nil {
		return before, after, err
	}
	if reflect.DeepEqual(old, now) {
		return before, after, domain.ErrNoLookChange
	}
	if err := c.looks.Update(ctx, now); err != nil {
		return before, after, err
	}
	both, err := c.dress(ctx, old, now)
	if err != nil {
		return before, after, err
	}
	return both[0], both[1], nil
}

// checkLook accepts a piece that has left the closet only if the look had it.
func (c *Closet) checkLook(ctx context.Context, l domain.Look, had []int64) (domain.Look, error) {
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return l, err
	}
	if l, err = l.Validated(known); err != nil {
		return l, err
	}
	o, err := c.dressOne(ctx, l)
	if err != nil {
		return l, err
	}
	if slices.ContainsFunc(o.Missing, func(id int64) bool { return !slices.Contains(had, id) }) {
		return l, domain.ErrPieceNotFound
	}
	return l, nil
}

func (c *Closet) dressOne(ctx context.Context, l domain.Look) (domain.Outfit, error) {
	o, err := c.dress(ctx, l)
	if err != nil {
		return domain.Outfit{}, err
	}
	return o[0], nil
}

func (c *Closet) dress(ctx context.Context, looks ...domain.Look) ([]domain.Outfit, error) {
	pieces, err := c.pieces.List(ctx, false)
	if err != nil {
		return nil, err
	}
	groups, err := c.categories.Groups(ctx)
	if err != nil {
		return nil, err
	}
	used, err := c.wears.Usages(ctx)
	if err != nil {
		return nil, err
	}
	inCloset := make(map[int64]domain.Piece, len(pieces))
	for _, p := range pieces {
		inCloset[p.ID] = p
	}
	out := make([]domain.Outfit, len(looks))
	for i, l := range looks {
		out[i] = l.Dress(inCloset, groups, c.TshirtTemp)
		out[i].Usage = used.Looks[l.ID]
	}
	return out, nil
}
