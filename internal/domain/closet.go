package domain

import (
	"context"
	"reflect"
	"time"
)

type Pieces interface {
	List(ctx context.Context, removed bool) ([]Piece, error)
	Create(ctx context.Context, c Change) (Change, error)
	// It is atomic: nothing else writes between decide and the save.
	Update(ctx context.Context, id int64, decide func(Piece) (Change, error)) (Change, error)
}

type Photos interface {
	Save(id string, raw []byte) error
	Load(id string) ([]byte, error)
	Check(id string) error
}

type Closet struct {
	Info
	pieces     Pieces
	changes    Changes
	photos     Photos
	categories Categories
}

func (c *Closet) Search(ctx context.Context, f Filter) ([]Piece, error) {
	all, err := c.pieces.List(ctx, f.Removed)
	if err != nil {
		return nil, err
	}
	return f.Apply(all), nil
}

func (c *Closet) Add(ctx context.Context, who string, p Piece) (Change, error) {
	p.ID, p.Removed = 0, false
	p, err := p.validated()
	if err != nil {
		return Change{}, err
	}
	if err := c.photosExist(p.Photos); err != nil {
		return Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return Change{}, err
	}
	if err := p.checkCategories(known); err != nil {
		return Change{}, err
	}
	return c.pieces.Create(ctx, change(who, Added, nil, p))
}

func (c *Closet) Edit(ctx context.Context, who string, id int64, e Edit) (Change, error) {
	if err := c.photosExist(e.AddPhotos); err != nil {
		return Change{}, err
	}
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return Change{}, err
	}
	return c.update(ctx, who, Edited, id, func(p Piece) (Piece, error) {
		p, err := p.with(e).validated()
		if err != nil {
			return p, err
		}
		return p, p.checkCategories(known)
	})
}

func (c *Closet) Remove(ctx context.Context, who string, id int64) (Change, error) {
	return c.update(ctx, who, Removed, id, func(p Piece) (Piece, error) { p.Removed = true; return p, nil })
}

func (c *Closet) SavePhoto(id string, raw []byte) error { return c.photos.Save(id, raw) }

func (c *Closet) Photo(id string) ([]byte, error) { return c.photos.Load(id) }

func (c *Closet) update(ctx context.Context, who string, a Action, id int64, f func(Piece) (Piece, error)) (Change, error) {
	return c.pieces.Update(ctx, id, func(before Piece) (Change, error) {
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
