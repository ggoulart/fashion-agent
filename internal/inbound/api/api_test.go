package api_test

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
	"testing/fstest"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/api"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

var built = fstest.MapFS{
	"index.html":        {Data: []byte(`<html data-theme="rose">site</html>`)},
	"static/index-1.js": {Data: []byte("js")},
}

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
	h, err := api.NewHandler(closets, func(r *http.Request) (string, error) {
		if email := r.Header.Get("Login"); email != "" {
			return email, nil
		}
		return "", errors.New("no login")
	}, built, slog.New(slog.DiscardHandler))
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
	s.must("POST", "/api/closets/um/categories", `{"kind":"brand","name":" adidas  Originals "}`)
	s.must("POST", "/api/closets/um/categories", `{"kind":"color","name":"preto"}`)
	a, b := s.must("POST", "/api/closets/um/photos", picture(t)).ID, s.must("POST", "/api/closets/um/photos", picture(t)).ID

	added := s.must("POST", "/api/closets/um/pieces", `{"name":" Casaco  novo ","brand":"adidas Originals","colors":["Preto"],"weathers":["Frio"],"photos":["`+a+`","`+b+`"],"official":true,"priceCents":4990,"layer":3,"warmth":8,"details":{"material":"lã"}}`)
	p := s.pieces()[0]
	if p.ID != added.Piece || p.Name != "Casaco novo" || p.Brand != "adidas Originals" || !slices.Equal(p.Colors, []string{"Preto"}) || !slices.Equal(p.Photos, []string{a, b}) || !p.Official || p.PriceCents != 4990 || p.Warmth != 8 || p.Details["Material"] != "lã" {
		t.Fatalf("added %+v", p)
	}

	url := "/api/closets/um/pieces/1"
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
	if code, _ := s.send("um@x.y", "POST", "/api/closets/um/changes/"+str(changed.Change)+"/undo", ""); code != 409 {
		t.Errorf("undoing an old change = %d", code)
	}
	if back := s.must("POST", "/api/closets/um/changes/"+str(removed.Change)+"/undo", ""); back.Removed || back.Piece != 1 || len(s.pieces()) != 1 {
		t.Errorf("undo = %+v", back)
	}
}

func TestOnlyTheOwnClosetChanges(t *testing.T) {
	s := open(t)
	change := s.must("POST", "/api/closets/um/pieces", `{"name":"Capa"}`).Change
	requests := [][3]string{
		{"POST", "/api/closets/um/pieces", `{"name":"x"}`}, {"PATCH", "/api/closets/um/pieces/1", `{"name":"x"}`}, {"DELETE", "/api/closets/um/pieces/1", ""},
		{"POST", "/api/closets/um/changes/" + str(change) + "/undo", ""}, {"POST", "/api/closets/um/photos", picture(t)}, {"POST", "/api/closets/um/categories", `{"kind":"color","name":"x"}`},
	}
	for _, r := range requests {
		for email, want := range map[string]int{"outro@x.y": 404, "ninguem@x.y": 404, "": 401} {
			if code, _ := s.send(email, r[0], r[1], r[2]); code != want {
				t.Errorf("%q %s %s = %d, want %d", email, r[0], r[1], code, want)
			}
		}
		if code, _ := s.send("um@x.y", r[0], r[1], r[2], "Sec-Fetch-Site", "cross-site"); code != 403 {
			t.Errorf("%s %s from another site = %d", r[0], r[1], code)
		}
	}
	if code, _ := s.send("outro@x.y", "POST", "/api/closets/outro/changes/"+str(change)+"/undo", ""); code != 404 {
		t.Errorf("undoing a change of another closet = %d", code)
	}
	if all := s.pieces(); len(all) != 1 || all[0].Name != "Capa" {
		t.Errorf("the closet changed: %+v", all)
	}
}

func TestBadRequestsAreExplained(t *testing.T) {
	s := open(t)
	s.must("POST", "/api/closets/um/pieces", `{"name":"Capa"}`)
	for _, r := range [][3]string{
		{"POST", "/api/closets/um/pieces", `{"name":" "}`}, {"POST", "/api/closets/um/pieces", `{"name":"x","type":"Nave"}`}, {"POST", "/api/closets/um/pieces", `{`}, {"POST", "/api/closets/um/pieces", `{"nome":"x"}`},
		{"POST", "/api/closets/um/pieces", `{"name":"x","photos":["` + strings.Repeat("0", 32) + `"]}`}, {"PATCH", "/api/closets/um/pieces/1", `{"photos":["../closet"]}`},
		{"PATCH", "/api/closets/um/pieces/1", `{"link":"javascript:alert(1)"}`}, {"PATCH", "/api/closets/um/pieces/1", `{"name":"` + strings.Repeat("a", 201) + `"}`},
		{"POST", "/api/closets/um/photos", "not a picture"}, {"POST", "/api/closets/um/photos", strings.Repeat("a", domain.MaxPhotoBytes+1)},
		{"POST", "/api/closets/um/categories", `{"kind":"type","name":"Nave"}`}, {"POST", "/api/closets/um/categories", `{"kind":"color","name":""}`},
	} {
		if code, a := s.send("um@x.y", r[0], r[1], r[2]); code != 422 && code != 404 || a.Error == "" {
			t.Errorf("%s %s %.60s = %d %q", r[0], r[1], r[2], code, a.Error)
		}
	}
	for _, url := range []string{"/api/closets/um/pieces/9", "/api/closets/um/pieces/x"} {
		if code, _ := s.send("um@x.y", "PATCH", url, `{"name":"x"}`); code != 404 {
			t.Errorf("%s = %d", url, code)
		}
	}
	if len(s.pieces()) != 1 {
		t.Error("a bad request added a piece")
	}
}

func (s site) get(email, url string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", url, nil)
	r.Header.Set("Login", email)
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return w
}

func TestTheFamilyReadsAndOthersDoNot(t *testing.T) {
	s := open(t)
	if err := errors.Join(s.closets.Create(t.Context(), "longe", "Closet longe"), s.closets.Assign(t.Context(), "longe@x.y", "longe")); err != nil {
		t.Fatal(err)
	}
	id := s.must("POST", "/api/closets/um/photos", picture(t)).ID
	s.must("POST", "/api/closets/um/pieces", `{"name":"Capa","photos":["`+id+`"]}`)
	for _, tc := range []struct {
		email string
		want  int
	}{{"um@x.y", 200}, {"outro@x.y", 200}, {"longe@x.y", 404}, {"ninguem@x.y", 404}, {"", 401}} {
		for _, url := range []string{"/api/closets/um", "/api/closets/um/photos/" + id + ".jpg"} {
			if code := s.get(tc.email, url).Code; code != tc.want {
				t.Errorf("%q at %s = %d, want %d", tc.email, url, code, tc.want)
			}
		}
	}
	for url, want := range map[string]int{"/api/closets/nenhum": 404, "/api/closets/um/photos/..%2f..%2fcloset.db": 404, "/api/closets/um/photos/" + strings.Repeat("0", 32) + ".jpg": 404, "/api/x": 404} {
		if code := s.get("um@x.y", url).Code; code != want {
			t.Errorf("%s = %d, want %d", url, code, want)
		}
	}
	if code := s.get("outro@x.y", "/api/closets/outro/photos/"+id+".jpg").Code; code != 404 {
		t.Errorf("a photo of another closet = %d", code)
	}
	for email, want := range map[string]string{
		"um@x.y":      `{"email":"um@x.y","name":"um","family":"Casa","own":"um","closets":[{"slug":"outro","name":"outro","pieces":0},{"slug":"um","name":"um","pieces":1}]}`,
		"longe@x.y":   `{"email":"longe@x.y","name":"longe","family":"","own":"longe","closets":[{"slug":"longe","name":"longe","pieces":0}]}`,
		"ninguem@x.y": `{"email":"ninguem@x.y","name":"","family":"","own":"","closets":[]}`,
	} {
		if got := strings.TrimSpace(s.get(email, "/api/account").Body.String()); got != want && !sameClosets(got, want) {
			t.Errorf("%s = %s", email, got)
		}
	}
}

func sameClosets(a, b string) bool {
	type account struct {
		Email, Name, Family, Own string
		Closets                  []struct {
			Slug, Name string
			Pieces     int
		}
	}
	var x, y account
	json.Unmarshal([]byte(a), &x)
	json.Unmarshal([]byte(b), &y)
	if x.Email != y.Email || x.Name != y.Name || x.Family != y.Family || x.Own != y.Own || len(x.Closets) != len(y.Closets) {
		return false
	}
	for _, c := range x.Closets {
		if !slices.Contains(y.Closets, c) {
			return false
		}
	}
	return true
}

func TestTheClosetIsRead(t *testing.T) {
	s := open(t)
	c, err := s.closets.Of(t.Context(), "um@x.y")
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]string{"Agasalho": "Casacos", "Calça": "Calças"} {
		if err := c.CreateCategory(t.Context(), domain.Category{Kind: domain.Types, Name: name, Group: in}); err != nil {
			t.Fatal(err)
		}
	}
	s.must("POST", "/api/closets/um/pieces", `{"name":"Fleece","type":"Agasalho","warmth":5,"layer":2,"details":{"Material":"lã"}}`)
	s.must("POST", "/api/closets/um/pieces", `{"name":"Casaco","type":"Agasalho"}`)
	s.must("POST", "/api/closets/um/pieces", `{"name":"Calça","type":"Calça"}`)
	if err := s.closets.SetTshirtTemp(t.Context(), "um", 20); err != nil {
		t.Fatal(err)
	}
	if c, err = s.closets.Of(t.Context(), "um@x.y"); err != nil {
		t.Fatal(err)
	}
	for _, l := range []domain.Look{{Name: "Certo", Pieces: []int64{1, 3}}, {Name: "Sem dado", Pieces: []int64{1, 2}}} {
		if _, err := c.SaveLook(t.Context(), l); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Wore(t.Context(), domain.Wear{Day: "2026-12-24", Pieces: []int64{1}}); err != nil {
		t.Fatal(err)
	}
	s.must("DELETE", "/api/closets/um/pieces/2", "")

	type usage struct {
		Days int
		Last string
	}
	var got struct {
		Own    bool
		Tshirt int
		Groups []struct{ Name string }
		Pieces []struct {
			ID      int64
			Colors  []string
			Details map[string]string
			Usage   usage
		}
		Looks []struct {
			Name    string
			Pieces  []int64
			Missing int
			GoodTo  *int
		}
	}
	body := s.get("um@x.y", "/api/closets/um").Body.Bytes()
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Own || got.Tshirt != 20 || len(got.Groups) != 17 || len(got.Pieces) != 2 || got.Pieces[0].Details["Material"] != "lã" || got.Pieces[0].Usage != (usage{1, "2026-12-24"}) || got.Pieces[1].Colors == nil {
		t.Errorf("closet = %s", body)
	}
	for _, l := range got.Looks {
		switch {
		case l.Name == "Certo" && (l.GoodTo == nil || *l.GoodTo != 15 || l.Missing != 0):
			t.Errorf("%+v", l)
		case l.Name == "Sem dado" && (l.GoodTo != nil || l.Missing != 1 || !slices.Equal(l.Pieces, []int64{1})):
			t.Errorf("%+v", l)
		}
	}
	if len(got.Looks) != 2 || bytes.Contains(body, []byte("null,\"colors")) {
		t.Errorf("looks = %+v", got.Looks)
	}
	if body := s.get("outro@x.y", "/api/closets/um").Body.String(); !strings.Contains(body, `"own":false`) {
		t.Error("the family owns the closet")
	}
}

func TestTheSiteOpensInTheChosenTheme(t *testing.T) {
	s := open(t)
	for cookie, want := range map[string]string{"": "rose", "theme=dark": "dark", "theme=light": "light", "theme=x": "rose"} {
		for _, url := range []string{"/", "/um/", "/um/pieces/1/edit"} {
			w := s.get("um@x.y", url, "Cookie", cookie)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `data-theme="`+want+`"`) || w.Header().Get("Cache-Control") != "no-cache" || w.Header().Get("Content-Security-Policy") == "" {
				t.Errorf("%s with %q = %d %s", url, cookie, w.Code, w.Body)
			}
		}
	}
	if w := s.get("", "/static/index-1.js"); w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("file = %d %v", w.Code, w.Header())
	}
}

func str(id int64) string { b, _ := json.Marshal(id); return string(b) }
