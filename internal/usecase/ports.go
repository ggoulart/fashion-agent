package usecase

import (
	"context"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

type Pieces interface {
	List(ctx context.Context, removed bool) ([]domain.Piece, error)
	Create(ctx context.Context, c domain.Change) (domain.Change, error)
	// It is atomic: nothing else writes between decide and the save.
	Update(ctx context.Context, id int64, decide func(domain.Piece) (domain.Change, error)) (domain.Change, error)
}

type Looks interface {
	List(ctx context.Context, removed bool) ([]domain.Look, error)
	Get(ctx context.Context, id int64) (domain.Look, error)
	Create(ctx context.Context, l domain.Look) (domain.Look, error)
	Update(ctx context.Context, l domain.Look) error
}

type Wears interface {
	Record(ctx context.Context, w domain.Wear) error
	Forget(ctx context.Context, day string, pieces []int64) error
	Usages(ctx context.Context) (domain.Usages, error)
}

type Changes interface {
	Latest(ctx context.Context, pieceID int64, limit int) ([]domain.Change, error)
	Find(ctx context.Context, id int64) (domain.Change, error)
	PhotosEverUsed(ctx context.Context) ([]string, error)
}

type Categories interface {
	CategoryNames(ctx context.Context) (map[domain.Kind][]string, error)
	Groups(ctx context.Context) ([]domain.Group, error)
	AddCategory(ctx context.Context, c domain.Category) error
	RemoveUnusedCategory(ctx context.Context, kind domain.Kind, name string) error
}

type Photos interface {
	Save(id string, raw []byte) error
	Load(id string) ([]byte, error)
	Check(id string) error
	OldestFirst() ([]string, error)
}

type Directory interface {
	Categories
	Closets(ctx context.Context) ([]domain.Summary, error)
	ClosetAt(ctx context.Context, slug string) (domain.Info, error)
	ClosetOf(ctx context.Context, email string) (domain.Info, error)
	CreateCloset(ctx context.Context, slug, name string) error
	RenameCloset(ctx context.Context, old, slug, name string) error
	SetTshirtTemp(ctx context.Context, slug string, degrees int64) error
	// SetFamily with an empty name takes the closet out of its family.
	SetFamily(ctx context.Context, slug, family string) error
	Assign(ctx context.Context, email, slug string) error
	Pieces(closetID int64) Pieces
	Changes(closetID int64) Changes
	Looks(closetID int64) Looks
	Wears(closetID int64) Wears
}

type Albums interface {
	Album(closetID int64) Photos
}
