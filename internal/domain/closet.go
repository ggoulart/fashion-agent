package domain

import (
	"context"
	"reflect"
	"time"
)

// Pieces is where pieces and their history are kept.
type Pieces interface {
	List(ctx context.Context, removed bool) ([]Piece, error)
	// Create stores c.After as a new piece and records c, filling in c.After.N and c.ID.
	// Like Update, it replaces each category by the spelling already in use, if any.
	Create(ctx context.Context, c Change) (Change, error)
	// Update calls decide with the current piece, then stores the After of the
	// change it returns and records the change, filling in its ID. It is atomic:
	// nothing else writes in between, and an error from decide changes nothing.
	// It returns ErrNoChange if only the spelling of categories would change.
	Update(ctx context.Context, n int64, decide func(Piece) (Change, error)) (Change, error)
	// History returns the latest changes, newest first; n = 0 means every piece.
	History(ctx context.Context, n int64, limit int) ([]Change, error)
	FindChange(ctx context.Context, id int64) (Change, error)
}

// Photos is where the pictures are kept.
type Photos interface {
	Save(id string, raw []byte) error
	Load(id string) ([]byte, error)
	// Check returns ErrPhotoNotFound unless the photo exists.
	Check(id string) error
}

// Closet is everything a person can do with their wardrobe.
type Closet struct {
	pieces Pieces
	photos Photos
}

func NewCloset(pieces Pieces, photos Photos) *Closet {
	return &Closet{pieces: pieces, photos: photos}
}

// Search returns the matching pieces ordered by number.
func (c *Closet) Search(ctx context.Context, f Filter) ([]Piece, error) {
	all, err := c.pieces.List(ctx, f.Removed)
	if err != nil {
		return nil, err
	}
	found := []Piece{}
	for _, p := range all {
		if f.match(p) {
			found = append(found, p)
		}
	}
	return found, nil
}

// Add creates a piece. The number is assigned here, never by the caller.
func (c *Closet) Add(ctx context.Context, who string, p Piece) (Change, error) {
	p.N, p.Removed = 0, false
	p, err := p.clean()
	if err != nil {
		return Change{}, err
	}
	if err := c.photosExist(p.Photos); err != nil {
		return Change{}, err
	}
	return c.pieces.Create(ctx, change(who, Added, nil, p))
}

// Edit changes a piece that hasn't been removed.
func (c *Closet) Edit(ctx context.Context, who string, n int64, e Edit) (Change, error) {
	if err := c.photosExist(e.AddPhotos); err != nil {
		return Change{}, err
	}
	return c.update(ctx, who, Edited, n, func(p Piece) (Piece, error) { return p.with(e).clean() })
}

// Remove hides a piece. Its data and photos stay, so it can be undone.
func (c *Closet) Remove(ctx context.Context, who string, n int64) (Change, error) {
	return c.update(ctx, who, Removed, n, func(p Piece) (Piece, error) { p.Removed = true; return p, nil })
}

// Undo reverts a change. The undo is itself a change and can be undone.
func (c *Closet) Undo(ctx context.Context, who string, changeID int64) (Change, error) {
	old, err := c.pieces.FindChange(ctx, changeID)
	if err != nil {
		return Change{}, err
	}
	return c.pieces.Update(ctx, old.After.N, func(now Piece) (Change, error) {
		back, err := old.revert(now)
		return change(who, Undid, &now, back), err
	})
}

// History returns up to 100 changes, newest first; n = 0 means every piece
// and limit = 0 means 20.
func (c *Closet) History(ctx context.Context, n int64, limit int) ([]Change, error) {
	if limit <= 0 {
		limit = 20
	}
	return c.pieces.History(ctx, n, min(limit, 100))
}

func (c *Closet) SavePhoto(id string, raw []byte) error { return c.photos.Save(id, raw) }

func (c *Closet) Photo(id string) ([]byte, error) { return c.photos.Load(id) }

func (c *Closet) update(ctx context.Context, who string, a Action, n int64, f func(Piece) (Piece, error)) (Change, error) {
	return c.pieces.Update(ctx, n, func(before Piece) (Change, error) {
		if before.Removed {
			return Change{}, ErrPieceNotFound
		}
		after, err := f(before)
		if err != nil {
			return Change{}, err
		}
		if reflect.DeepEqual(before, after) {
			return Change{}, ErrNoChange
		}
		return change(who, a, &before, after), nil
	})
}

func (c *Closet) photosExist(ids []string) error {
	for _, id := range ids {
		if err := c.photos.Check(id); err != nil {
			return err
		}
	}
	return nil
}

func change(who string, a Action, before *Piece, after Piece) Change {
	return Change{When: time.Now().UTC().Truncate(time.Second), Who: who, Action: a, Before: before, After: after}
}
