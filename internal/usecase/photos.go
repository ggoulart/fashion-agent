package usecase

import (
	"context"
	"slices"
)

func (c *Closet) SavePhoto(id string, raw []byte) error { return c.photos.Save(id, raw) }

func (c *Closet) Photo(id string) ([]byte, error) { return c.photos.Load(id) }

func (c *Closet) PendingPhotos(ctx context.Context) ([]string, error) {
	all, err := c.photos.OldestFirst()
	if err != nil {
		return nil, err
	}
	used, err := c.changes.PhotosEverUsed(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(id string) bool { return slices.Contains(used, id) }), nil
}

func (c *Closet) photosExist(ids []string) error {
	for _, id := range ids {
		if err := c.photos.Check(id); err != nil {
			return err
		}
	}
	return nil
}
