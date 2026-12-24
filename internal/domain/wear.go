package domain

import (
	"fmt"
	"time"
)

const (
	dayFormat    = "2006-01-02"
	maxWornInDay = 30
)

var (
	ErrBadDay      = UserError("o dia precisa ser uma data como 2026-12-24, de 2000 em diante, e não pode estar no futuro")
	ErrNothingWorn = UserError("diga as peças usadas ou o look")
	ErrTooMuchWorn = UserError(fmt.Sprintf("o limite é %d peças por registro", maxWornInDay))
	ErrNotWorn     = UserError("nenhuma dessas peças tem uso registrado nesse dia")
)

// Wear is what the person wore on a day. The pieces may differ from the look's.
type Wear struct {
	Day    string
	Look   int64 // 0 if it was no saved look
	Pieces []int64
}

// Usage counts days, not times in a day; Last is empty if there is no record.
type Usage struct {
	Days int64
	Last string
}

type Usages struct {
	Pieces, Looks map[int64]Usage
}

func (w Wear) Validated(now time.Time) (Wear, error) {
	w.Pieces = unique(w.Pieces)
	day, err := time.Parse(dayFormat, w.Day)
	// The person may be up to 14 hours ahead of UTC.
	if err != nil || day.Year() < 2000 || day.After(now.UTC().Add(14*time.Hour)) {
		return w, ErrBadDay
	}
	switch {
	case len(w.Pieces) == 0:
		return w, ErrNothingWorn
	case len(w.Pieces) > maxWornInDay:
		return w, ErrTooMuchWorn
	}
	return w, nil
}
