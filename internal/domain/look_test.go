package domain

import (
	"errors"
	"reflect"
	"testing"
)

func TestLookTemperature(t *testing.T) {
	groups := []Group{{Name: "Casacos", Types: []string{"Agasalho"}}, {Name: "Calças", Types: []string{"Calça"}}}
	in := map[int64]Piece{
		1: {ID: 1, Type: "Agasalho", Warmth: 10}, 2: {ID: 2, Type: "Agasalho", Warmth: 6},
		3: {ID: 3, Type: "Calça"}, 4: {ID: 4, Type: "Agasalho"},
	}
	for _, tc := range []struct {
		pieces []int64
		tshirt int64
		goodTo int64
		known  bool
	}{
		{[]int64{1, 3}, 17, 7, true},
		{[]int64{1, 2, 3}, 15, -1, true},
		{[]int64{1, 3}, 0, 0, false},
		{[]int64{1, 4}, 17, 0, false},
		{[]int64{1, 9}, 17, 0, false},
		{[]int64{3}, 17, 0, false},
	} {
		if o := (Look{Pieces: tc.pieces}).Dress(in, groups, tc.tshirt); o.Known != tc.known || o.Known && o.GoodTo != tc.goodTo {
			t.Errorf("%v from %d °C: good to %d, known %v", tc.pieces, tc.tshirt, o.GoodTo, o.Known)
		}
	}
	if o := (Look{Pieces: []int64{3, 9, 1}}).Dress(in, groups, 17); len(o.Worn) != 2 || o.Worn[0].ID != 3 || !reflect.DeepEqual(o.Missing, []int64{9}) {
		t.Errorf("outfit = %+v", o)
	}
}

func TestLookIsChecked(t *testing.T) {
	known := map[Kind][]string{Occasions: {"Festa"}}
	for want, l := range map[error]Look{
		nil:            {Name: "x", Pieces: []int64{1, 2, 2}, Occasions: []string{"Festa", "Festa"}},
		ErrNoLookName:  {Name: " ", Pieces: []int64{1, 2}},
		ErrBadLookSize: {Name: "x", Pieces: []int64{1, 1}},
	} {
		got, err := l.Validated(known)
		if !errors.Is(err, want) || err == nil && (len(got.Pieces) != 2 || len(got.Occasions) != 1) {
			t.Errorf("%+v: %+v, %v", l, got, err)
		}
	}
	if _, err := (Look{Name: "x", Pieces: []int64{1, 2}, Occasions: []string{"Nada"}}).Validated(known); err == nil {
		t.Error("accepted an unknown occasion")
	}
}
