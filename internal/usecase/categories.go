package usecase

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func (c *Closet) Categories(ctx context.Context) (map[domain.Kind][]string, error) {
	return c.categories.CategoryNames(ctx)
}

func (c *Closet) Groups(ctx context.Context) ([]domain.Group, error) {
	return c.categories.Groups(ctx)
}

func (c *Closet) CreateCategory(ctx context.Context, category domain.Category) error {
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return err
	}
	groups, err := c.categories.Groups(ctx)
	if err != nil {
		return err
	}
	if err := category.CheckNew(known, groups); err != nil {
		return err
	}
	return c.categories.AddCategory(ctx, category)
}

func (c *Closet) RemoveCategory(ctx context.Context, kind domain.Kind, name string) error {
	known, err := c.categories.CategoryNames(ctx)
	if err != nil {
		return err
	}
	if err := domain.CheckRemovableCategory(known, kind, name); err != nil {
		return err
	}
	return c.categories.RemoveUnusedCategory(ctx, kind, name)
}
