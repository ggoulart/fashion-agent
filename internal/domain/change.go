package domain

import (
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

func NewChange(who string, a Action, before *Piece, after Piece) Change {
	return Change{When: time.Now().UTC().Truncate(time.Second), Who: who, Action: a, Before: before, After: after}
}

func (c Change) Revert(now Piece) (Piece, error) {
	if !reflect.DeepEqual(now, c.After) {
		return Piece{}, ErrConflict
	}
	if c.Before == nil {
		now.Removed = true
		return now, nil
	}
	return *c.Before, nil
}
