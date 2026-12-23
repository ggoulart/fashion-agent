package domain

import (
	"context"
	"regexp"
	"strings"
)

var (
	ErrNoCloset  = UserError("esta conta ainda não tem um closet")
	ErrBadCloset = UserError("o endereço do closet só aceita letras minúsculas, números e hífens, e o nome não pode ficar vazio")
	ErrBadEmail  = UserError("e-mail inválido")
)

type Info struct {
	ID   int64
	Slug string
	Name string
}

type Summary struct {
	Info
	Pieces int
}

type Directory interface {
	Categories
	Closets(ctx context.Context) ([]Summary, error)
	ClosetAt(ctx context.Context, slug string) (Info, error)
	ClosetOf(ctx context.Context, email string) (Info, error)
	CreateCloset(ctx context.Context, slug, name string) error
	RenameCloset(ctx context.Context, old, slug, name string) error
	Assign(ctx context.Context, email, slug string) error
	Pieces(closetID int64) Pieces
	Changes(closetID int64) Changes
}

type Albums interface {
	Album(closetID int64) Photos
}

type Closets struct {
	dir    Directory
	albums Albums
}

func NewClosets(dir Directory, albums Albums) *Closets { return &Closets{dir, albums} }

func (c *Closets) List(ctx context.Context) ([]Summary, error) { return c.dir.Closets(ctx) }

func (c *Closets) Of(ctx context.Context, email string) (*Closet, error) {
	info, err := c.dir.ClosetOf(ctx, cleanEmail(email))
	if err != nil {
		return nil, err
	}
	return c.open(info), nil
}

func (c *Closets) At(ctx context.Context, slug string) (*Closet, error) {
	info, err := c.dir.ClosetAt(ctx, slug)
	if err != nil {
		return nil, err
	}
	return c.open(info), nil
}

func (c *Closets) open(info Info) *Closet {
	return &Closet{Info: info, pieces: c.dir.Pieces(info.ID), changes: c.dir.Changes(info.ID), photos: c.albums.Album(info.ID), categories: c.dir}
}

func (c *Closets) Create(ctx context.Context, slug, name string) error {
	name = strings.TrimSpace(name)
	if !validCloset(slug, name) {
		return ErrBadCloset
	}
	return c.dir.CreateCloset(ctx, slug, name)
}

func (c *Closets) Rename(ctx context.Context, old, slug, name string) error {
	name = strings.TrimSpace(name)
	if !validCloset(slug, name) {
		return ErrBadCloset
	}
	return c.dir.RenameCloset(ctx, old, slug, name)
}

func (c *Closets) Assign(ctx context.Context, email, slug string) error {
	email = cleanEmail(email)
	if at := strings.Index(email, "@"); at < 1 || at == len(email)-1 || strings.ContainsAny(email, " \t\n") {
		return ErrBadEmail
	}
	return c.dir.Assign(ctx, email, slug)
}

var slugFormat = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validCloset(slug, name string) bool {
	return slugFormat.MatchString(slug) && len(slug) <= 40 && slug != "static" && name != "" && len(name) <= 200
}

func cleanEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
