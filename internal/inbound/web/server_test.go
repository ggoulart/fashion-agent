package web

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type fakeDir struct {
	usecase.Directory
	closets []domain.Summary
	pieces  []domain.Piece
}

func (f fakeDir) Closets(context.Context) ([]domain.Summary, error) { return f.closets, nil }

func (f fakeDir) ClosetAt(_ context.Context, slug string) (domain.Info, error) {
	for _, c := range f.closets {
		if c.Slug == slug {
			return c.Info, nil
		}
	}
	return domain.Info{}, domain.ErrNoCloset
}

func (f fakeDir) Pieces(id int64) usecase.Pieces {
	if id == 1 {
		return fakePieces{all: f.pieces}
	}
	return fakePieces{}
}

func (fakeDir) Groups(context.Context) ([]domain.Group, error) {
	return []domain.Group{{Name: "Blusas", Tab: "Roupas", Types: []string{"Blusa", "Tricô"}}, {Name: "Calçados", Tab: "Calçados", Types: []string{"Bota"}},
		{Name: "Acessórios", Tab: "Acessórios", Types: []string{"Relógio"}}}, nil
}

func (fakeDir) Changes(int64) usecase.Changes { return nil }

type fakePieces struct {
	usecase.Pieces
	all []domain.Piece
}

func (f fakePieces) List(context.Context, bool) ([]domain.Piece, error) { return f.all, nil }

type fakeAlbums struct{}

func (fakeAlbums) Album(id int64) usecase.Photos { return fakePhotos{own: id == 1} }

type fakePhotos struct {
	usecase.Photos
	own bool
}

func (f fakePhotos) Load(id string) ([]byte, error) {
	if !f.own || id != photoID {
		return nil, domain.ErrPhotoNotFound
	}
	return []byte("jpeg"), nil
}

const photoID = "0123456789abcdef0123456789abcdef"

var twoClosets = []domain.Summary{{Info: domain.Info{ID: 1, Slug: "um", Name: "Closet <A>"}, Pieces: 4}, {Info: domain.Info{ID: 2, Slug: "outro", Name: "Closet B"}}}

func get(t *testing.T, url string) (int, string, *httptest.ResponseRecorder) {
	t.Helper()
	return visit(t, twoClosets, "/um"+url)
}

func visit(t *testing.T, closets []domain.Summary, url string, cookies ...*http.Cookie) (int, string, *httptest.ResponseRecorder) {
	t.Helper()
	h, err := NewHandler(usecase.NewClosets(fakeDir{closets: closets, pieces: []domain.Piece{
		{ID: 1, Name: "Regata", Type: "Blusa", Colors: []string{"Preto"}, Weathers: []string{"Calor"}, Brand: "Adidas"},
		{ID: 2, Name: "Blusa de lã", Type: "Tricô", Colors: []string{"Preto", "Branco"}, Weathers: []string{"Frio"}, Official: true,
			Photos: []string{photoID, photoID}, Link: "https://www.loja.example/x?a=1&b=2", LinkText: "Tricô Loja", PriceCents: 3105,
			Details: map[string]string{"Decote": "V", "Ajuste": "Slim", "Material": "lã"}},
		{ID: 3, Name: `<script>alert(1)</script>`, Type: "Bota", Colors: []string{"Cinza"}, Weathers: []string{"Frio"}},
		{ID: 14, Name: "Capa"},
	}}, fakeAlbums{}), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", url, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String(), w
}

var cardLink = regexp.MustCompile(`href="pecas/(\d+)"`)

func TestClosetFilters(t *testing.T) {
	for url, want := range map[string]string{
		"/":                                 "2 1 3 14",
		"/?aba=roupas":                      "2 1",
		"/?aba=calcados":                    "3",
		"/?aba=Cal%C3%A7ados":               "3",
		"/?aba=acessorios":                  "2 1 3 14",
		"/?grupo=Outros":                    "14",
		"/?aba=looks":                       "",
		"/?grupo=Blusas":                    "2 1",
		"/?grupo=Blusas&temp=Frio":          "2",
		"/?cor=Branco&cor=Cinza":            "2 3",
		"/?cor=Preto&temp=Calor":            "1",
		"/?cor=Preto&temp=Calor&marca=Nike": "1",
		"/?marca=Sem+marca":                 "2 3 14",
		"/?busca=la":                        "2",
		"/?busca=%231":                      "1",
		"/?busca=nada":                      "",
	} {
		code, body, _ := get(t, url)
		var got []string
		for _, m := range cardLink.FindAllStringSubmatch(body, -1) {
			got = append(got, m[1])
		}
		if code != 200 || strings.Join(got, " ") != want {
			t.Errorf("%s = %d %v, want %s", url, code, got, want)
		}
	}
	if _, body, _ := get(t, "/?cor=Preto&temp=Calor"); !strings.Contains(body, `href="./?temp=Calor" aria-label="Tirar o filtro Preto"`) {
		t.Error("no link to drop one filter")
	}
}

func TestTabsNeedPieces(t *testing.T) {
	_, page, _ := get(t, "/?aba=calcados")
	if !strings.Contains(page, `aria-current="page">Calçados</a>`) || strings.Contains(page, "Acessórios") || !strings.Contains(page, ">Roupas</a>") {
		t.Error("wrong tabs")
	}
	if _, page, _ := visit(t, twoClosets, "/outro/"); strings.Contains(page, ">Roupas</a>") {
		t.Error("an empty closet has tabs")
	}
}

func TestOnlyClothesFillTheFrame(t *testing.T) {
	_, page, _ := get(t, "/")
	if !strings.Contains(page, `class="card whole" href="pecas/3"`) || !strings.Contains(page, `class="card" href="pecas/2"`) {
		t.Error("wrong frames")
	}
}

func TestLongFiltersFold(t *testing.T) {
	var ps []domain.Piece
	for _, brand := range strings.Split("a b c d e f g h i j z z", " ") {
		ps = append(ps, domain.Piece{Brand: brand})
	}
	brands := func(asked ...string) dimension {
		return newDimension("marca", "Marca", optionsOf(ps, func(p domain.Piece) []string { return []string{p.Brand} }, asked))
	}
	if d := brands("a"); d.Options[0].Value != "z" || len(d.Options) != 8 || len(d.More) != 3 || d.MoreOpen {
		t.Errorf("got %+v", d)
	}
	if d := brands("j"); !d.MoreOpen {
		t.Error("a chosen brand is hidden")
	}
	ps = ps[1:]
	if d := brands(); len(d.Options) != 10 || d.More != nil {
		t.Errorf("a short list was folded: %+v", d)
	}
}

func TestPiecePage(t *testing.T) {
	_, body, _ := get(t, "/pecas/2")
	for _, want := range []string{"<b>€31,05</b>", "Tricô Loja", "<span>loja.example</span>", `href="https://www.loja.example/x?a=1&amp;b=2"`, "../fotos/" + photoID + ".jpg"} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %s", want)
		}
	}
	if m, a, d := strings.Index(body, "<dt>Material"), strings.Index(body, "<dt>Ajuste"), strings.Index(body, "<dt>Decote"); m < 0 || m > a || a > d {
		t.Errorf("details out of order: %d %d %d", m, a, d)
	}
	if _, body, _ := get(t, "/pecas/3"); strings.Contains(body, "<script>alert") {
		t.Error("piece name was not escaped")
	}
}

func TestPieceWarmth(t *testing.T) {
	for _, tc := range []struct {
		piece  domain.Piece
		tshirt int64
		want   []detail
	}{
		{domain.Piece{}, 17, nil},
		{domain.Piece{Layer: 2, Warmth: 6}, 0, []detail{{"Posição", "No meio"}, {"Esquenta", "6 °C"}}},
		{domain.Piece{Layer: 3, Warmth: 18}, 17, []detail{{"Posição", "Por fora"}, {"Esquenta", "18 °C"}, {"Só com camiseta", "até -1 °C"}}},
	} {
		if got := newPiecePage(tc.piece, tc.tshirt).Warmth; !slices.Equal(got, tc.want) {
			t.Errorf("warmth = %v, want %v", got, tc.want)
		}
	}
}

func TestOtherRoutes(t *testing.T) {
	for url, want := range map[string]int{
		"/fotos/" + photoID + ".jpg":                 200,
		"/fotos/" + strings.Repeat("0", 32) + ".jpg": 404,
		"/fotos/..%2f..%2fcloset.db":                 404,
		"/pecas/99":                                  404,
		"/pecas/x":                                   404,
		"/outra":                                     404,
	} {
		code, _, w := get(t, url)
		if code != want {
			t.Errorf("%s = %d, want %d", url, code, want)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s has no CSP", url)
		}
	}
}

func TestAssetsHaveVersionedAddresses(t *testing.T) {
	_, page, _ := get(t, "/")
	for _, name := range []string{"style.css", "site.js", "art.svg"} {
		url := regexp.MustCompile(`/static/` + name + `\?v=[0-9a-f]{12}"`).FindString(page)
		if url == "" || strings.Contains(page, "/static/"+name+`"`) {
			t.Errorf("%s has no version in its address", name)
			continue
		}
		if code, _, _ := visit(t, twoClosets, strings.TrimSuffix(url, `"`)); code != 200 {
			t.Errorf("%s = %d", url, code)
		}
	}
}

func TestClosetsHaveTheirOwnAddresses(t *testing.T) {
	if _, page, _ := visit(t, twoClosets, "/"); !strings.Contains(page, `href="/um/">Closet &lt;A&gt;<`) || !strings.Contains(page, `href="/outro/"`) {
		t.Error("the first page doesn't list the closets")
	}
	if code, _, w := visit(t, twoClosets[:1], "/"); code != 302 || w.Header().Get("Location") != "/um/" {
		t.Errorf("one closet: %d %s", code, w.Header().Get("Location"))
	}
	if code, page, _ := visit(t, twoClosets, "/outro/"); code != 200 || cardLink.MatchString(page) || !strings.Contains(page, "Closet B") || !strings.Contains(page, "ainda está vazio") {
		t.Errorf("the empty closet: %d", code)
	}
	for url, want := range map[string]int{
		"/static/style.css":                200,
		"/outro/pecas/1":                   404,
		"/outro/fotos/" + photoID + ".jpg": 404,
		"/nenhum/":                         404,
		"/nenhum/pecas/1":                  404,
		"/pecas/1":                         404,
		"/fotos/" + photoID + ".jpg":       404,
	} {
		if code, _, _ := visit(t, twoClosets, url); code != want {
			t.Errorf("%s = %d, want %d", url, code, want)
		}
	}
	if code, _, w := visit(t, twoClosets, "/um"); w.Header().Get("Location") != "/um/" {
		t.Errorf("/um = %d", code)
	}
}

func TestMenu(t *testing.T) {
	_, page, w := visit(t, twoClosets, "/um/?grupo=Blusas")
	for _, want := range []string{
		`<a href="/um/" aria-current="true"><span class="mono" aria-hidden="true">&lt;</span><span><b>&lt;A&gt;</b><small>4 peças</small>`,
		`<a href="/outro/"><span class="mono" aria-hidden="true">B</span><span><b>B</b><small>vazio</small>`,
		`class="open-menu" href="/?lista"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %s", want)
		}
	}
	if _, page, _ := visit(t, twoClosets[:1], "/um/"); strings.Contains(page, "menu") {
		t.Error("a menu with nothing to choose")
	}

	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "um" || !cookies[0].HttpOnly {
		t.Fatalf("cookies = %v", cookies)
	}
	if code, _, w := visit(t, twoClosets, "/", cookies...); code != 302 || w.Header().Get("Location") != "/um/" {
		t.Errorf("/ after opening a closet: %d", code)
	}
	if code, _, _ := visit(t, twoClosets, "/?lista", cookies...); code != 200 {
		t.Errorf("the list: %d", code)
	}
	if code, _, _ := visit(t, twoClosets, "/", &http.Cookie{Name: "closet", Value: "/evil.example"}); code != 200 {
		t.Errorf("unknown closet in the cookie: %d", code)
	}
}
