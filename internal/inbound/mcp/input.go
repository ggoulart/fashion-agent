package mcp

import (
	"cmp"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/clean"
)

const (
	defaultChanges = 20
	maxChanges     = 100
)

func (in addInput) piece() (domain.Piece, error) {
	var c clean.Fields
	return domain.Piece{
		Name: c.Text(in.Name), Type: c.Text(in.Type), Brand: c.Text(in.Brand), Doubt: c.Text(in.Doubt),
		Colors: c.Names(in.Colors), Weathers: c.Names(in.Weathers), Occasions: c.Names(in.Occasions),
		Link: strings.TrimSpace(in.Link), LinkText: c.Text(in.LinkText), PriceCents: in.PriceCents, Layer: in.Layer, Warmth: in.Warmth,
		Details: c.Details(in.Details), Official: in.Official, Photos: in.Photos,
	}, c.Err
}

func (in editInput) edit() (domain.Edit, error) {
	var c clean.Fields
	return domain.Edit{
		Name: clean.IfSent(in.Name, c.Text), Type: clean.IfSent(in.Type, c.Text), Brand: clean.IfSent(in.Brand, c.Text), Doubt: clean.IfSent(in.Doubt, c.Text),
		Colors: c.Names(in.Colors), Weathers: c.Names(in.Weathers), Occasions: c.Names(in.Occasions),
		Link: clean.IfSent(in.Link, strings.TrimSpace), LinkText: clean.IfSent(in.LinkText, c.Text), PriceCents: in.PriceCents, Layer: in.Layer, Warmth: in.Warmth,
		Details: c.Details(in.Details), Official: in.Official, AddPhotos: in.AddPhotos, RemovePhotos: in.RemovePhotos,
	}, c.Err
}

func (in historyInput) limit() int {
	return min(cmp.Or(max(in.Limit, 0), defaultChanges), maxChanges)
}
