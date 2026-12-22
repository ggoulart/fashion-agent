package domain

import (
	"errors"
	"reflect"
	"time"
)

var (
	ErrChangeNotFound = errors.New("mudança não encontrada")
	ErrConflict       = errors.New("essa mudança já foi desfeita ou a peça mudou depois dela: veja o histórico e desfaça primeiro a mais recente")
)

type Action string

const (
	Added   Action = "adicionou"
	Edited  Action = "editou"
	Removed Action = "removeu"
	Undid   Action = "desfez"
)

// Change is one entry of the history. Before is nil when the piece was created.
type Change struct {
	ID     int64
	When   time.Time
	Who    string
	Action Action
	Before *Piece
	After  Piece
}

// revert returns the piece as it was before c, unless something else has
// happened to it since.
func (c Change) revert(now Piece) (Piece, error) {
	if !reflect.DeepEqual(now, c.After) {
		return Piece{}, ErrConflict
	}
	if c.Before == nil { // undoing a creation
		now.Removed = true
		return now, nil
	}
	return *c.Before, nil
}
