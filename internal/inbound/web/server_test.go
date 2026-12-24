package web

import (
	"context"
	"errors"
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

func (f fakeDir) Closets(context.Context) ([]domain.Summary, error) {
	return slices.Clone(f.closets), nil
}

func (f fakeDir) ClosetAt(_ context.Context, slug string) (domain.Info, error) {
	for _, c := range f.closets {
		if c.Slug == slug {
			return c.Info, nil
		}
	}
	return domain.Info{}, domain.ErrNoCloset
}

func (f fakeDir) ClosetOf(_ context.Context, email string) (domain.Info, error) {
	switch {
	case email == "um@x.y":
		return f.closets[0].Info, nil
	case email == "outro@x.y" && len(f.closets) > 1:
		return f.closets[1].Info, nil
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

type fakeWears struct {
	usecase.Wears
	all domain.Usages
}

func (f fakeWears) Usages(context.Context) (domain.Usages, error) { return f.all, nil }

func (fakeDir) Wears(id int64) usecase.Wears {
	if id != 1 {
		return fakeWears{}
	}
	return fakeWears{all: domain.Usages{Pieces: map[int64]domain.Usage{2: {Days: 6, Last: "2026-12-24"}}, Looks: map[int64]domain.Usage{1: {Days: 1, Last: "2027-03-02"}}}}
}

type fakeLooks struct {
	usecase.Looks
	all []domain.Look
}

func (f fakeLooks) List(context.Context, bool) ([]domain.Look, error) { return f.all, nil }

func (fakeDir) Looks(id int64) usecase.Looks {
	if id != 1 {
		return fakeLooks{}
	}
	return fakeLooks{all: []domain.Look{
		{ID: 2, Name: "Frio <b>", Note: "Por fora", Occasions: []string{"Jantar", "Trabalho"}, Pieces: []int64{2, 1, 3, 14, 99}},
		{ID: 1, Name: "Calor", Occasions: []string{"Trabalho"}, Pieces: []int64{1, 3}},
	}}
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
	return open(t, "um@x.y", "/um"+url)
}

func open(t *testing.T, email, url string) (int, string, *httptest.ResponseRecorder) {
	t.Helper()
	who := func(*http.Request) (string, error) {
		if email == "" {
			return "", errors.New("no login")
		}
		return email, nil
	}
	h, err := NewHandler(usecase.NewClosets(fakeDir{closets: twoClosets, pieces: []domain.Piece{
		{ID: 1, Name: "Regata", Type: "Blusa", Colors: []string{"Preto"}, Weathers: []string{"Calor"}, Brand: "Adidas"},
		{ID: 2, Name: "Blusa de lã", Type: "Tricô", Colors: []string{"Preto", "Branco"}, Weathers: []string{"Frio"}, Official: true,
			Photos: []string{photoID, photoID}, Link: "https://www.loja.example/x?a=1&b=2", LinkText: "Tricô Loja", PriceCents: 3105,
			Details: map[string]string{"Decote": "V", "Ajuste": "Slim", "Material": "lã"}},
		{ID: 3, Name: `<script>alert(1)</script>`, Type: "Bota", Colors: []string{"Cinza"}, Weathers: []string{"Frio"}},
		{ID: 14, Name: "Capa", Doubt: "falta o tamanho"},
	}}, fakeAlbums{}), who, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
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
		"/?ver=novidades":                   "14 3 2 1",
		"/?ver=novidades&cor=Preto":         "2 1",
		"/?ver=conferir":                    "14",
		"/?ver=conferir&busca=regata":       "",
		"/?ver=outra":                       "2 1 3 14",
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

func TestLooks(t *testing.T) {
	lookLink := regexp.MustCompile(`href="looks/(\d+)"`)
	for url, want := range map[string]string{"/?aba=looks": "2 1", "/?aba=Looks&ocasiao=Jantar": "2", "/?aba=Looks&ocasiao=Trabalho": "2 1", "/?aba=Looks&ocasiao=Nada": "2 1"} {
		_, page, _ := get(t, url)
		var got []string
		for _, m := range lookLink.FindAllStringSubmatch(page, -1) {
			got = append(got, m[1])
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s = %v, want %s", url, got, want)
		}
	}
	_, page, _ := get(t, "/?aba=looks")
	if !strings.Contains(page, `src="fotos/`+photoID) || !strings.Contains(page, "falta uma peça") || !strings.Contains(page, `class="cover of4"`) || !strings.Contains(page, `ocasiao=Jantar">Jantar<`) {
		t.Error("wrong list of looks")
	}
	_, page, _ = get(t, "/looks/2")
	for _, want := range []string{"Frio &lt;b&gt;", "Por fora", "Jantar, Trabalho", `href="../pecas/14"`, `src="../fotos/` + photoID, "Falta uma peça", `href="/um/?aba=Looks"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the look has no %s", want)
		}
	}
	if _, page, _ := get(t, "/pecas/2"); !strings.Contains(page, `href="../looks/2"`) || strings.Contains(page, `href="../looks/1"`) {
		t.Error("the piece doesn't tell its looks")
	}
	if _, page, _ := open(t, "outro@x.y", "/outro/?aba=looks"); !strings.Contains(page, "Nenhum look salvo") {
		t.Error("no hint on how to save a look")
	}
}

func TestUsageIsShown(t *testing.T) {
	for url, want := range map[string]string{"/pecas/2": "Usada 6 vezes, a última em 24/12/2026", "/looks/1": "Usado 1 vez, em 02/03/2027", "/pecas/1": "", "/looks/2": ""} {
		_, page, _ := get(t, url)
		if want == "" && strings.Contains(page, `class="used"`) || !strings.Contains(page, want) {
			t.Errorf("%s doesn't say %q", url, want)
		}
	}
}

func TestTabsNeedPieces(t *testing.T) {
	_, page, _ := get(t, "/?aba=calcados")
	if !strings.Contains(page, `aria-current="page">Calçados</a>`) || strings.Contains(page, "Acessórios") || !strings.Contains(page, ">Roupas</a>") {
		t.Error("wrong tabs")
	}
	if _, page, _ := open(t, "um@x.y", "/outro/"); strings.Contains(page, ">Roupas</a>") {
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
		"/looks/1": 200, "/looks/9": 404, "/looks/x": 404,
		"/fotos/..%2f..%2fcloset.db": 404,
		"/pecas/99":                  404,
		"/pecas/x":                   404,
		"/outra":                     404,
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
		if code, _, _ := open(t, "", strings.TrimSuffix(url, `"`)); code != 200 {
			t.Errorf("%s = %d", url, code)
		}
	}
}

func TestEachPersonSeesOnlyWhatTheyMay(t *testing.T) {
	photo := "fotos/" + photoID + ".jpg"
	for _, tc := range []struct {
		email, url string
		want       int
	}{
		{"um@x.y", "/um/", 200}, {"um@x.y", "/um/pecas/1", 200}, {"um@x.y", "/um/looks/1", 200}, {"outro@x.y", "/um/looks/1", 404}, {"outro@x.y", "/outro/looks/1", 404}, {"", "/um/looks/1", 401}, {"um@x.y", "/um/" + photo, 200},
		{"um@x.y", "/outro/", 404}, {"um@x.y", "/nenhum/", 404}, {"um@x.y", "/pecas/1", 404},
		{"outro@x.y", "/outro/", 200}, {"outro@x.y", "/um/", 404}, {"outro@x.y", "/um/pecas/1", 404}, {"outro@x.y", "/um/" + photo, 404},
		{"ninguem@x.y", "/", 403}, {"ninguem@x.y", "/um/", 404}, {"ninguem@x.y", "/um/" + photo, 404},
		{"", "/", 401}, {"", "/um/", 401}, {"", "/um/pecas/1", 401}, {"", "/um/" + photo, 401}, {"", "/nenhum/", 401}, {"", "/x/y", 401},
	} {
		if code, _, _ := open(t, tc.email, tc.url); code != tc.want {
			t.Errorf("%q at %s = %d, want %d", tc.email, tc.url, code, tc.want)
		}
	}
	for email, home := range map[string]string{"um@x.y": "/um/", "outro@x.y": "/outro/"} {
		if code, _, w := open(t, email, "/"); code != 302 || w.Header().Get("Location") != home {
			t.Errorf("%s: %d %s", email, code, w.Header().Get("Location"))
		}
	}
	if _, page, _ := open(t, "um@x.y", "/?lista"); !strings.Contains(page, `href="/um/">Closet &lt;A&gt;<`) || strings.Contains(page, "outro") {
		t.Error("wrong list of closets")
	}
	if _, page, _ := open(t, "um@x.y", "/um/"); strings.Contains(page, "outro") {
		t.Error("the page tells about another closet")
	}
	if _, page, _ := open(t, "outro@x.y", "/outro/"); cardLink.MatchString(page) || !strings.Contains(page, "ainda está vazio") {
		t.Error("the empty closet is not empty")
	}
}

func TestMenu(t *testing.T) {
	groups, _ := fakeDir{}.Groups(t.Context())
	family := slices.Clone(twoClosets)
	for i := range family {
		family[i].Family = "Casa"
	}
	own, other := family[1].Info, family[0].Info
	pieces := []domain.Piece{{ID: 1, Type: "Bota", Doubt: "?"}}

	m := newMenu(own, other, family, pieces, groups, pageURL("aba", "Calçados"))
	if m.Name != "B" || m.Initial != "B" || m.Family != "Casa" {
		t.Errorf("the menu is not of the person logged in: %+v", m)
	}
	if want := []menuCloset{{"Meu closet", "/outro/", 0, false}, {"<A>", "/um/", 4, true}}; !slices.Equal(m.Closets, want) {
		t.Errorf("closets = %+v", m.Closets)
	}
	if want := []link{{"Tudo", "/um/", false}, {"Calçados", "/um/?aba=Cal%C3%A7ados", true}, {"Looks", "/um/?aba=Looks", false}}; !slices.Equal(m.Sections, want) {
		t.Errorf("sections = %+v", m.Sections)
	}
	if m.News == nil || m.News.URL != "/um/?ver=novidades" || m.ToCheck == nil || m.ToCheck.URL != "/um/?ver=conferir" {
		t.Errorf("views = %+v %+v", m.News, m.ToCheck)
	}

	m = newMenu(own, own, family[1:], nil, groups, pageURL())
	if m.Closets != nil || m.News != nil || m.ToCheck != nil || !m.Sections[0].Current {
		t.Errorf("menu of an empty closet = %+v", m)
	}
}

func TestMenuIsOnEveryClosetPage(t *testing.T) {
	for url, current := range map[string]string{"/": "/um/", "/?ver=novidades": "/um/?ver=novidades", "/?ver=conferir": "/um/?ver=conferir", "/pecas/1": ""} {
		_, page, _ := get(t, url)
		if !strings.Contains(page, `href="/cdn-cgi/access/logout"`) || !strings.Contains(page, `href="/um/?aba=Roupas"`) {
			t.Errorf("%s has no menu", url)
		}
		if current != "" && !strings.Contains(page, `href="`+current+`" aria-current="page"`) {
			t.Errorf("%s is not marked in the menu", url)
		}
	}
	if _, page, _ := get(t, "/?ver=conferir"); !strings.Contains(page, "<em>falta o tamanho</em>") {
		t.Error("the doubt is not shown")
	}
	if _, page, _ := get(t, "/"); strings.Contains(page, "<em>") {
		t.Error("the doubt is shown outside its list")
	}
}
