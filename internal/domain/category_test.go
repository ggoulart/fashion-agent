package domain

import (
	"errors"
	"testing"
)

func TestParseKind(t *testing.T) {
	for in, want := range map[string]Kind{"occasion": Occasions, "Type": Types, "color": Colors} {
		if got, err := ParseKind(in); got != want || err != nil {
			t.Errorf("%s = %q, %v", in, got, err)
		}
	}
	if _, err := ParseKind("size"); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("unknown kind: %v", err)
	}
}
