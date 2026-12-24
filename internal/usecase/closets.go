package usecase

import (
	"context"
	"slices"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type Closets struct {
	dir    Directory
	albums Albums
}

func NewClosets(dir Directory, albums Albums) *Closets { return &Closets{dir, albums} }

func (c *Closets) List(ctx context.Context) ([]domain.Summary, error) { return c.dir.Closets(ctx) }

func (c *Closets) Of(ctx context.Context, email string) (*Closet, error) {
	email, err := domain.ParseEmail(email)
	if err != nil {
		return nil, err
	}
	info, err := c.dir.ClosetOf(ctx, email)
	if err != nil {
		return nil, err
	}
	return c.open(info), nil
}

// VisibleTo lists the closets a person may look at on the site. Their agent
// reaches only the one from Of.
func (c *Closets) VisibleTo(ctx context.Context, email string) ([]domain.Summary, error) {
	own, err := c.Of(ctx, email)
	if err != nil {
		return nil, err
	}
	all, err := c.dir.Closets(ctx)
	return slices.DeleteFunc(all, func(other domain.Summary) bool { return !own.MaySee(other.Info) }), err
}

func (c *Closets) At(ctx context.Context, slug string) (*Closet, error) {
	info, err := c.dir.ClosetAt(ctx, slug)
	if err != nil {
		return nil, err
	}
	return c.open(info), nil
}

func (c *Closets) open(info domain.Info) *Closet {
	return &Closet{Info: info, pieces: c.dir.Pieces(info.ID), changes: c.dir.Changes(info.ID), looks: c.dir.Looks(info.ID), wears: c.dir.Wears(info.ID), photos: c.albums.Album(info.ID), categories: c.dir}
}

func (c *Closets) Create(ctx context.Context, slug, name string) error {
	name = strings.TrimSpace(name)
	if err := domain.CheckCloset(slug, name); err != nil {
		return err
	}
	return c.dir.CreateCloset(ctx, slug, name)
}

func (c *Closets) Rename(ctx context.Context, old, slug, name string) error {
	name = strings.TrimSpace(name)
	if err := domain.CheckCloset(slug, name); err != nil {
		return err
	}
	return c.dir.RenameCloset(ctx, old, slug, name)
}

func (c *Closets) SetTshirtTemp(ctx context.Context, slug string, degrees int64) error {
	if err := domain.CheckTshirtTemp(degrees); err != nil {
		return err
	}
	return c.dir.SetTshirtTemp(ctx, slug, degrees)
}

func (c *Closets) SetFamily(ctx context.Context, slug, family string) error {
	family = strings.TrimSpace(family)
	if len(family) > 200 {
		return domain.ErrBadFamily
	}
	return c.dir.SetFamily(ctx, slug, family)
}

func (c *Closets) Assign(ctx context.Context, email, slug string) error {
	email, err := domain.ParseEmail(email)
	if err != nil {
		return err
	}
	return c.dir.Assign(ctx, email, slug)
}

type Closet struct {
	domain.Info
	pieces     Pieces
	changes    Changes
	looks      Looks
	wears      Wears
	photos     Photos
	categories Categories
}
