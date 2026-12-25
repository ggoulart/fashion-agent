package domain

import (
	"errors"
	"maps"
	"strconv"
	"strings"
	"testing"
)

func TestValidated(t *testing.T) {
	letters := strings.Split("abcdefghijklmnopqrstu", "")
	details := map[string]string{}
	for i := range maxDetails + 1 {
		details[strconv.Itoa(i)] = "x"
	}
	for name, tc := range map[string]struct {
		p    Piece
		want error
	}{
		"only a name":      {Piece{Name: "x"}, nil},
		"no name":          {Piece{Name: " \n"}, ErrNoName},
		"at the limits":    {Piece{Name: "x", Colors: letters[:maxNames], Photos: letters[:maxPhotos], PriceCents: maxPrice}, nil},
		"too many colors":  {Piece{Name: "x", Colors: letters}, ErrTooManyNames},
		"too many photos":  {Piece{Name: "x", Photos: letters[:maxPhotos+1]}, ErrTooManyPhotos},
		"too many details": {Piece{Name: "x", Details: details}, ErrTooManyDetails},
		"negative price":   {Piece{Name: "x", PriceCents: -1}, ErrBadPrice},
		"price too high":   {Piece{Name: "x", PriceCents: maxPrice + 1}, ErrBadPrice},
		"web link":         {Piece{Name: "x", Link: "https://loja.example/saia?cor=preto#p"}, nil},
		"script link":      {Piece{Name: "x", Link: "javascript:alert(1)"}, ErrBadLink},
		"no scheme":        {Piece{Name: "x", Link: "loja.example/saia"}, ErrBadLink},
		"no host":          {Piece{Name: "x", Link: "https://"}, ErrBadLink},
		"relative link":    {Piece{Name: "x", Link: "//loja.example"}, ErrBadLink},
		"long link":        {Piece{Name: "x", Link: "https://a.example/" + strings.Repeat("x", maxLink)}, ErrBadLink},
	} {
		if _, err := tc.p.Validated(); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
}

func TestValidatedTidiesUp(t *testing.T) {
	p, err := Piece{
		Name: "x", LinkText: "sobra", Official: true, Colors: []string{"Preto", "Preto"},
		Details: map[string]string{"Cano": "33", "Vazio": ""},
	}.Validated()
	if err != nil {
		t.Fatal(err)
	}
	if p.LinkText != "" || p.Official || len(p.Colors) != 1 || p.Photos == nil || !maps.Equal(p.Details, map[string]string{"Cano": "33"}) {
		t.Errorf("got %+v", p)
	}
}

func TestOfficialIsAboutTheFirstPhoto(t *testing.T) {
	yes := true
	for name, tc := range map[string]struct {
		edit Edit
		want bool
	}{
		"another photo removed": {Edit{RemovePhotos: []string{"b"}}, true},
		"photo added":           {Edit{AddPhotos: []string{"c"}}, true},
		"first photo removed":   {Edit{RemovePhotos: []string{"a"}}, false},
		"no photos left":        {Edit{RemovePhotos: []string{"a", "b"}}, false},
		"replaced by another":   {Edit{RemovePhotos: []string{"a", "b"}, AddPhotos: []string{"c"}, Official: &yes}, true},
		"official, no photo":    {Edit{RemovePhotos: []string{"a", "b"}, Official: &yes}, false},
	} {
		p, err := Piece{Name: "Saia", Official: true, Photos: []string{"a", "b"}}.With(tc.edit).Validated()
		if err != nil || p.Official != tc.want {
			t.Errorf("%s: official = %v, %v", name, p.Official, err)
		}
	}
}

func TestClearingFields(t *testing.T) {
	price, none, empty := int64(4300), int64(0), ""
	before := Piece{Name: "Saia", Link: "https://loja.example/x", LinkText: "Loja", PriceCents: 2299}
	if p := before.With(Edit{PriceCents: &price}); p.PriceCents != 4300 || before.PriceCents != 2299 {
		t.Errorf("new price: %+v", p)
	}
	p, err := before.With(Edit{PriceCents: &none, Link: &empty}).Validated()
	if err != nil || p.PriceCents != 0 || p.Link != "" || p.LinkText != "" {
		t.Errorf("cleared: %+v, %v", p, err)
	}
}

func TestEditPutsPhotosInAnotherOrder(t *testing.T) {
	p := Piece{Photos: []string{"a", "b"}, Official: true}
	yes := true
	for _, tc := range []struct {
		edit     Edit
		photos   string
		official bool
	}{
		{Edit{}, "a b", true}, {Edit{Photos: []string{"b", "a"}}, "b a", false}, {Edit{Photos: []string{"a", "c"}}, "a c", true},
		{Edit{Photos: []string{"b"}, Official: &yes}, "b", true}, {Edit{Photos: []string{}}, "", false},
	} {
		if got := p.With(tc.edit); strings.Join(got.Photos, " ") != tc.photos || got.Official != tc.official {
			t.Errorf("%+v = %v %v", tc.edit, got.Photos, got.Official)
		}
	}
}
