package domain

import (
	"context"
	"reflect"
	"time"
)

var (
	ErrChangeNotFound = UserError("mudança não encontrada")
	ErrConflict       = UserError("essa mudança já foi desfeita ou a peça mudou depois dela: veja o histórico e desfaça primeiro a mais recente")
)

type Action string

const (
	Added   Action = "adicionou"
	Edited  Action = "editou"
	Removed Action = "removeu"
	Undid   Action = "desfez"
)

type Change struct {
	ID     int64
	When   time.Time
	Who    string
	Action Action
	Before *Piece
	After  Piece
}

type Changes interface {
	Latest(ctx context.Context, pieceID int64, limit int) ([]Change, error)
	Find(ctx context.Context, id int64) (Change, error)
}

func (c *Closet) History(ctx context.Context, id int64, limit int) ([]Change, error) {
	return c.changes.Latest(ctx, id, limit)
}

func (c *Closet) Undo(ctx context.Context, who string, changeID int64) (Change, error) {
	old, err := c.changes.Find(ctx, changeID)
	if err != nil {
		return Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return Change{}, err
	}
	return c.pieces.Update(ctx, old.After.ID, func(now Piece) (Change, error) {
		back, err := old.revert(now)
		if err != nil {
			return Change{}, err
		}
		return change(who, Undid, &now, back), back.checkCategories(known)
	})
}

func (c Change) revert(now Piece) (Piece, error) {
	if !reflect.DeepEqual(now, c.After) {
		return Piece{}, ErrConflict
	}
	if c.Before == nil {
		now.Removed = true
		return now, nil
	}
	return *c.Before, nil
}
