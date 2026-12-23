package usecase

import (
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

func TestPendingPhotos(t *testing.T) {
	c, ctx := newCloset(t), t.Context()
	id := add(t, c, domain.Piece{Name: "Saia", Photos: []string{"a", "c"}}).After.ID
	if _, err := c.Edit(ctx, "ela", id, domain.Edit{RemovePhotos: []string{"c"}}); err != nil {
		t.Fatal(err)
	}
	if got, err := c.PendingPhotos(ctx); err != nil || strings.Join(got, "") != "bdefghijk" {
		t.Errorf("pending = %v, %v", got, err)
	}
}
