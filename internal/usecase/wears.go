package usecase

import (
	"context"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func (c *Closet) Usages(ctx context.Context) (domain.Usages, error) { return c.wears.Usages(ctx) }

// Wore records a day. Without pieces, it takes those of the look.
func (c *Closet) Wore(ctx context.Context, w domain.Wear) ([]domain.Piece, error) {
	all, err := c.pieces.List(ctx, false)
	if err != nil {
		return nil, err
	}
	inCloset := make(map[int64]domain.Piece, len(all))
	for _, p := range all {
		inCloset[p.ID] = p
	}
	if w.Look != 0 {
		l, err := c.looks.Get(ctx, w.Look)
		if err != nil {
			return nil, err
		}
		if l.Removed {
			return nil, domain.ErrLookNotFound
		}
		if len(w.Pieces) == 0 {
			for _, p := range l.Dress(inCloset, nil, 0).Worn {
				w.Pieces = append(w.Pieces, p.ID)
			}
		}
	}
	if w, err = w.Validated(time.Now()); err != nil {
		return nil, err
	}
	var worn []domain.Piece
	for _, id := range w.Pieces {
		p, ok := inCloset[id]
		if !ok {
			return nil, domain.ErrPieceNotFound
		}
		worn = append(worn, p)
	}
	return worn, c.wears.Record(ctx, w)
}

func (c *Closet) DidNotWear(ctx context.Context, day string, pieces []int64) error {
	w, err := domain.Wear{Day: day, Pieces: pieces}.Validated(time.Now())
	if err != nil {
		return err
	}
	return c.wears.Forget(ctx, w.Day, w.Pieces)
}
