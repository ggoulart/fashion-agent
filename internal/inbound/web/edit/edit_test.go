package edit_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/web"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type site struct {
	t       *testing.T
	h       http.Handler
	closets *usecase.Closets
}

func open(t *testing.T) site {
	t.Helper()
	db, err := sqlite.Open(t.TempDir() + "/closet.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	album, err := photos.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { album.Close() })
	closets := usecase.NewClosets(db, album)
	for slug, email := range map[string]string{"um": "um@x.y", "outro": "outro@x.y"} {
		if err := errors.Join(closets.Create(t.Context(), slug, "Closet "+slug), closets.Assign(t.Context(), email, slug), closets.SetFamily(t.Context(), slug, "Casa")); err != nil {
			t.Fatal(err)
		}
	}
	h, err := web.NewHandler(closets, func(r *http.Request) (string, error) {
		if email := r.Header.Get("Login"); email != "" {
			return email, nil
		}
		return "", errors.New("no login")
	}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return site{t, h, closets}
}

type answer struct {
	Piece, Change   int64
	Removed         bool
	ID, Name, Error string
}

func (s site) send(email, method, url, body string, header ...string) (int, answer) {
	s.t.Helper()
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("Login", email)
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	var a answer
	json.Unmarshal(w.Body.Bytes(), &a)
	return w.Code, a
}

func (s site) must(method, url, body string) answer {
	s.t.Helper()
	code, a := s.send("um@x.y", method, url, body)
	if code != 200 {
		s.t.Fatalf("%s %s = %d %s", method, url, code, a.Error)
	}
	return a
}

func (s site) pieces() []domain.Piece {
	s.t.Helper()
	c, err := s.closets.Of(s.t.Context(), "um@x.y")
	if err != nil {
		s.t.Fatal(err)
	}
	all, err := c.Search(s.t.Context(), domain.Filter{})
	if err != nil {
		s.t.Fatal(err)
	}
	return all
}

func picture(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 30, 40)), nil); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestAPieceIsAddedChangedRemovedAndBroughtBack(t *testing.T) {
	s := open(t)
	s.must("POST", "/um/categorias", `{"kind":"marca","name":" adidas  Originals "}`)
	s.must("POST", "/um/categorias", `{"kind":"cor","name":"preto"}`)
	a, b := s.must("POST", "/um/fotos", picture(t)).ID, s.must("POST", "/um/fotos", picture(t)).ID

	added := s.must("POST", "/um/pecas", `{"name":" Casaco  novo ","brand":"adidas Originals","colors":["Preto"],"weathers":["Frio"],"photos":["`+a+`","`+b+`"],"official":true,"priceCents":4990,"layer":3,"warmth":8,"details":{"material":"lã"}}`)
	p := s.pieces()[0]
	if p.ID != added.Piece || p.Name != "Casaco novo" || p.Brand != "adidas Originals" || !slices.Equal(p.Colors, []string{"Preto"}) || !slices.Equal(p.Photos, []string{a, b}) || !p.Official || p.PriceCents != 4990 || p.Warmth != 8 || p.Details["Material"] != "lã" {
		t.Fatalf("added %+v", p)
	}

	url := "/um/pecas/1"
	changed := s.must("PATCH", url, `{"photos":["`+b+`","`+a+`"],"official":false,"brand":"","details":{"Material":""}}`)
	p = s.pieces()[0]
	if p.Name != "Casaco novo" || p.Brand != "" || p.Official || !slices.Equal(p.Photos, []string{b, a}) || len(p.Details) != 0 || p.Warmth != 8 {
		t.Fatalf("changed %+v", p)
	}
	if code, a := s.send("um@x.y", "PATCH", url, `{"warmth":8}`); code != 422 || a.Error == "" {
		t.Errorf("no change = %d %q", code, a.Error)
	}

	removed := s.must("DELETE", url, "")
	if !removed.Removed || len(s.pieces()) != 0 {
		t.Error("the piece was not removed")
	}
	if code, _ := s.send("um@x.y", "POST", "/um/mudancas/"+str(changed.Change)+"/desfazer", ""); code != 409 {
		t.Errorf("undoing an old change = %d", code)
	}
	if back := s.must("POST", "/um/mudancas/"+str(removed.Change)+"/desfazer", ""); back.Removed || back.Piece != 1 || len(s.pieces()) != 1 {
		t.Errorf("undo = %+v", back)
	}
}

func TestOnlyTheOwnClosetChanges(t *testing.T) {
	s := open(t)
	change := s.must("POST", "/um/pecas", `{"name":"Capa"}`).Change
	requests := [][3]string{
		{"POST", "/um/pecas", `{"name":"x"}`}, {"PATCH", "/um/pecas/1", `{"name":"x"}`}, {"DELETE", "/um/pecas/1", ""},
		{"POST", "/um/mudancas/" + str(change) + "/desfazer", ""}, {"POST", "/um/fotos", picture(t)}, {"POST", "/um/categorias", `{"kind":"cor","name":"x"}`},
		{"GET", "/um/pecas/nova", ""}, {"GET", "/um/pecas/1/editar", ""},
	}
	for _, r := range requests {
		for email, want := range map[string]int{"outro@x.y": 404, "ninguem@x.y": 404, "": 401} {
			for _, theme := range []string{"claro", "rose"} {
				if code, _ := s.send(email, r[0], r[1], r[2], "Cookie", "tema="+theme); code != want {
					t.Errorf("%q %s %s (%s) = %d, want %d", email, r[0], r[1], theme, code, want)
				}
			}
		}
		if r[0] == "GET" {
			continue
		}
		if code, _ := s.send("um@x.y", r[0], r[1], r[2], "Sec-Fetch-Site", "cross-site"); code != 403 {
			t.Errorf("%s %s from another site = %d", r[0], r[1], code)
		}
	}
	if code, _ := s.send("outro@x.y", "POST", "/outro/mudancas/"+str(change)+"/desfazer", ""); code != 404 {
		t.Errorf("undoing a change of another closet = %d", code)
	}
	if all := s.pieces(); len(all) != 1 || all[0].Name != "Capa" {
		t.Errorf("the closet changed: %+v", all)
	}
}

func TestBadRequestsAreExplained(t *testing.T) {
	s := open(t)
	s.must("POST", "/um/pecas", `{"name":"Capa"}`)
	for _, r := range [][3]string{
		{"POST", "/um/pecas", `{"name":" "}`}, {"POST", "/um/pecas", `{"name":"x","type":"Nave"}`}, {"POST", "/um/pecas", `{`}, {"POST", "/um/pecas", `{"nome":"x"}`},
		{"POST", "/um/pecas", `{"name":"x","photos":["` + strings.Repeat("0", 32) + `"]}`}, {"PATCH", "/um/pecas/1", `{"photos":["../closet"]}`},
		{"PATCH", "/um/pecas/1", `{"link":"javascript:alert(1)"}`}, {"PATCH", "/um/pecas/1", `{"name":"` + strings.Repeat("a", 201) + `"}`},
		{"POST", "/um/fotos", "not a picture"}, {"POST", "/um/fotos", strings.Repeat("a", domain.MaxPhotoBytes+1)},
		{"POST", "/um/categorias", `{"kind":"tipo","name":"Nave"}`}, {"POST", "/um/categorias", `{"kind":"cor","name":""}`},
	} {
		if code, a := s.send("um@x.y", r[0], r[1], r[2]); code != 422 || a.Error == "" {
			t.Errorf("%s %s %.60s = %d %q", r[0], r[1], r[2], code, a.Error)
		}
	}
	for _, url := range []string{"/um/pecas/9", "/um/pecas/x"} {
		if code, _ := s.send("um@x.y", "PATCH", url, `{"name":"x"}`); code != 404 {
			t.Errorf("%s = %d", url, code)
		}
	}
	if len(s.pieces()) != 1 {
		t.Error("a bad request added a piece")
	}
}

func TestFormPagesAndButtons(t *testing.T) {
	s := open(t)
	s.must("POST", "/um/pecas", `{"name":"</script><b>Capa"}`)
	page := func(email, theme, url string) (int, string) {
		r := httptest.NewRequest("GET", url, nil)
		r.Header.Set("Login", email)
		r.AddCookie(&http.Cookie{Name: "tema", Value: theme})
		w := httptest.NewRecorder()
		s.h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	for _, theme := range []string{"claro", "escuro", "rose"} {
		for url, want := range map[string]int{"/um/pecas/nova": 200, "/um/pecas/1/editar": 200, "/um/pecas/2/editar": 404, "/um/pecas/0/editar": 404, "/um/pecas/x/editar": 404} {
			code, body := page("um@x.y", theme, url)
			if code != want {
				t.Errorf("%s %s = %d, want %d", theme, url, code, want)
			}
			if code != 200 {
				continue
			}
			_, data, _ := strings.Cut(body, `id="form-data">`)
			data, _, _ = strings.Cut(data, "</script>")
			var form struct {
				Closet string
				Piece  *struct{ Name string }
			}
			if err := json.Unmarshal([]byte(data), &form); err != nil || form.Closet != "um" {
				t.Errorf("%s %s: %v %+v", theme, url, err, form)
			}
			if form.Piece != nil && form.Piece.Name != "</script><b>Capa" {
				t.Errorf("name = %q", form.Piece.Name)
			}
		}
		for url, button := range map[string]string{"/um/?ver=novidades": `href="pecas/nova"`, "/um/pecas/1": `href="1/editar"`} {
			if _, body := page("um@x.y", theme, url); !strings.Contains(body, button) {
				t.Errorf("%s %s has no button", theme, url)
			}
			if code, body := page("outro@x.y", theme, url); code != 200 || strings.Contains(body, button) {
				t.Errorf("%s %s: the family sees the button (%d)", theme, url, code)
			}
		}
	}
}

func str(id int64) string { b, _ := json.Marshal(id); return string(b) }
