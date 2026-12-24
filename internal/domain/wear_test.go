package domain

import (
	"errors"
	"testing"
	"time"
)

func TestWearIsChecked(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		day    string
		pieces []int64
		want   error
	}{
		{"2026-12-24", []int64{1, 2, 1}, nil},
		{"2026-12-25", []int64{1}, nil}, // already tomorrow in the far east
		{"2026-12-26", []int64{1}, ErrBadDay},
		{"24/12/2026", []int64{1}, ErrBadDay},
		{"2026-02-30", []int64{1}, ErrBadDay},
		{"1999-01-01", []int64{1}, ErrBadDay},
		{"2026-12-24", nil, ErrNothingWorn},
		{"2026-12-24", make31(), ErrTooMuchWorn},
	} {
		got, err := Wear{Day: tc.day, Pieces: tc.pieces}.Validated(now)
		if !errors.Is(err, tc.want) || err == nil && len(got.Pieces) > 2 {
			t.Errorf("%s %v: %v, %v", tc.day, tc.pieces, got, err)
		}
	}
}

func make31() (out []int64) {
	for i := range int64(31) {
		out = append(out, i)
	}
	return out
}
