package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/web"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
	"github.com/ggoulart/fashion-agent/internal/usecase"
	"github.com/go-jose/go-jose/v4"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const aud = "aud-do-closet"

type team struct {
	*httptest.Server
	key *rsa.PrivateKey
}

func fakeAccess(t *testing.T) *team {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/cdn-cgi/access/certs", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
			{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"},
		}})
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return &team{s, key}
}

func (a *team) token(t *testing.T, key *rsa.PrivateKey, change map[string]any) string {
	t.Helper()
	claims := map[string]any{
		"iss": a.URL, "aud": []string{aud}, "sub": "u1", "email": "ela@example.com",
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	for k, v := range change {
		if v == nil {
			delete(claims, k)
		} else {
			claims[k] = v
		}
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "k1"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(claims)
	obj, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := obj.CompactSerialize()
	return s
}

func start(t *testing.T, cfg config) *httptest.Server {
	t.Helper()
	store, err := photos.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	pieces, err := sqlite.Open(t.TempDir() + "/closet.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pieces.Close() })
	srv := httptest.NewUnstartedServer(nil)
	cfg.publicURL = "http://" + srv.Listener.Addr().String()
	closets := usecase.NewClosets(pieces, store)
	for user, slug := range map[string]string{"ela@example.com": "dela", " Ele@Example.com": "dele"} {
		if err := errors.Join(closets.Create(t.Context(), slug, "Closet "+slug), closets.Assign(t.Context(), user, slug), closets.SetFamily(t.Context(), slug, "Casa")); err != nil {
			t.Fatal(err)
		}
	}
	for kind, names := range map[domain.Kind][]string{domain.Types: {"Blusa", "Saia", "Bota"}, domain.Brands: {"Zara", "Hering"}, domain.Colors: {"Azul", "Branco", "Verde"}} {
		for _, name := range names {
			if err := pieces.AddCategory(t.Context(), domain.Category{Kind: kind, Name: name, Group: "Calçados"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	h, err := newMux(t.Context(), cfg, closets, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	srv.Config.Handler = h
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

type withHeader struct{ name, value string }

func (h withHeader) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if h.value != "" {
		r.Header.Set(h.name, h.value)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func connect(t *testing.T, url string, rt http.RoundTripper) *sdk.ClientSession {
	t.Helper()
	c := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	s, err := c.Connect(t.Context(), &sdk.StreamableClientTransport{Endpoint: url + "/mcp", HTTPClient: &http.Client{Transport: rt}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func call(t *testing.T, s *sdk.ClientSession, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	r, err := s.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r
}

func field(t *testing.T, r *sdk.CallToolResult, name string) string {
	t.Helper()
	m, _ := r.StructuredContent.(map[string]any)
	v, _ := m[name].(string)
	if r.IsError || v == "" {
		t.Fatalf("no %s in %+v", name, r)
	}
	return v
}

func photo(t *testing.T) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestLoginIsRequired(t *testing.T) {
	a := fakeAccess(t)
	srv := start(t, config{teamDomain: a.URL, aud: aud})
	other, _ := rsa.GenerateKey(rand.Reader, 2048)

	good := a.token(t, a.key, nil)
	for name, tc := range map[string]struct {
		header, value string
		want          int
	}{
		"valid":                     {"Cf-Access-Jwt-Assertion", good, 200},
		"missing":                   {"X", "", 401},
		"garbage":                   {"Cf-Access-Jwt-Assertion", "abc", 401},
		"expired":                   {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}), 401},
		"not yet valid":             {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"nbf": time.Now().Add(time.Hour).Unix()}), 401},
		"another app":               {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"aud": []string{"immich"}}), 401},
		"another team":              {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"iss": "https://x.cloudflareaccess.com"}), 401},
		"forged signature":          {"Cf-Access-Jwt-Assertion", a.token(t, other, nil), 401},
		"service token":             {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"email": nil}), 401},
		"valid but in wrong header": {"Authorization", "Bearer " + good, 401},
	} {
		req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set(tc.header, tc.value)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status %d, want %d (%s)", name, resp.StatusCode, tc.want, body)
		}
	}
}

func TestPhotoBoxFlow(t *testing.T) {
	a := fakeAccess(t)
	srv := start(t, config{teamDomain: a.URL, aud: aud})
	s := connect(t, srv.URL, withHeader{"Cf-Access-Jwt-Assertion", a.token(t, a.key, nil)})

	if got := call(t, s, "ping", nil).Content[0].(*sdk.TextContent).Text; !strings.Contains(got, "ela@example.com") {
		t.Errorf("ping = %q", got)
	}

	tools, err := s.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var uri string
	for _, tool := range tools.Tools {
		ui, _ := tool.Meta["ui"].(map[string]any)
		switch tool.Name {
		case "adicionar_foto":
			uri, _ = ui["resourceUri"].(string)
		case "salvar_foto":
			if v, _ := ui["visibility"].([]any); !slices.Equal(v, []any{"app"}) {
				t.Errorf("salvar_foto visibility = %v", v)
			}
		case "criar_link_upload":
			t.Error("upload links must be off by default")
		}
	}
	res, err := s.ReadResource(t.Context(), &sdk.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Contents[0]; c.MIMEType != "text/html;profile=mcp-app" || !strings.Contains(c.Text, "globalThis.McpApp=") {
		t.Error("photo box resource is wrong")
	}

	id := field(t, call(t, s, "salvar_foto", map[string]any{"imagem_base64": base64.StdEncoding.EncodeToString(photo(t))}), "foto_id")
	img, ok := call(t, s, "ver_foto", map[string]any{"foto_id": id}).Content[0].(*sdk.ImageContent)
	if !ok || img.MIMEType != "image/jpeg" || len(img.Data) == 0 {
		t.Error("ver_foto returned no image")
	}
	for _, args := range []map[string]any{{"imagem_base64": "b2k="}, {"imagem_base64": "%%"}} {
		if !call(t, s, "salvar_foto", args).IsError {
			t.Errorf("accepted %v", args)
		}
	}
	if !call(t, s, "ver_foto", map[string]any{"foto_id": "../../etc/passwd"}).IsError {
		t.Error("path traversal accepted")
	}
}

func TestPieceTools(t *testing.T) {
	a := fakeAccess(t)
	srv := start(t, config{teamDomain: a.URL, aud: aud})
	s := connect(t, srv.URL, withHeader{"Cf-Access-Jwt-Assertion", a.token(t, a.key, nil)})
	ok := func(name string, args map[string]any) map[string]any {
		t.Helper()
		r := call(t, s, name, args)
		if r.IsError {
			t.Fatalf("%s: %s", name, r.Content[0].(*sdk.TextContent).Text)
		}
		return r.StructuredContent.(map[string]any)
	}
	total := func(args map[string]any) string { t.Helper(); return fmt.Sprint(ok("listar_pecas", args)["total"]) }

	if got := total(nil); got != "0" {
		t.Errorf("a new closet has %v pieces", got)
	}
	id := field(t, call(t, s, "salvar_foto", map[string]any{"imagem_base64": base64.StdEncoding.EncodeToString(photo(t))}), "foto_id")
	added := ok("adicionar_peca", map[string]any{"peca": "Tricô", "tipo": "Blusa", "cores": []string{"Azul", "Branco"}, "marca": "Zara", "fotos": []string{id},
		"link": "https://loja.example/x", "link_texto": "Loja", "preco_centavos": 2299, "detalhes": map[string]any{"Material": "lã"}, "foto_oficial": true})
	n := added["depois"].(map[string]any)["id"]
	if added["quem"] != "ela@example.com" {
		t.Errorf("author = %v", added["quem"])
	}
	edited := ok("editar_peca", map[string]any{"id": n, "cores": []string{"Verde"}, "marca": "Hering", "link_texto": "Saia Loja", "preco_centavos": 4300, "posicao": 2, "aquece": 6})
	if p := edited["depois"].(map[string]any); fmt.Sprint(p["cores"]) != "[Verde]" || p["marca"] != "Hering" || fmt.Sprint(p["detalhes"], p["foto_oficial"]) != "map[Material:lã] true" || p["tipo"] != "Blusa" || len(p["fotos"].([]any)) != 1 ||
		p["link"] != "https://loja.example/x" || p["link_texto"] != "Saia Loja" || fmt.Sprintf("%v %v %v", p["preco_centavos"], p["posicao"], p["aquece"]) != "4300 2 6" {
		t.Errorf("after edit: %v", p)
	}
	if p := ok("editar_peca", map[string]any{"id": n, "cores": []string{}})["depois"].(map[string]any); fmt.Sprint(p["cores"]) != "[]" {
		t.Errorf("colors not cleared: %v", p)
	} else if fmt.Sprintf("%v %v", p["posicao"], p["aquece"]) != "2 6" {
		t.Errorf("warmth was lost: %v", p)
	}
	ok("editar_peca", map[string]any{"id": n, "cores": []string{"Verde"}})
	removed := ok("remover_peca", map[string]any{"id": n})
	if total(nil) != "0" || total(map[string]any{"removidas": true}) != "1" {
		t.Error("removed piece still listed")
	}
	ok("desfazer", map[string]any{"mudanca_id": removed["mudanca_id"]})
	if total(map[string]any{"busca": "trico verde"}) != "1" {
		t.Error("piece did not come back")
	}
	if h := ok("historico", map[string]any{"id": n})["mudancas"].([]any); len(h) != 6 {
		t.Errorf("history has %d entries", len(h))
	}

	for name, args := range map[string]map[string]any{
		"adicionar_peca": {"peca": "X", "tipo": "Blusa", "fotos": []string{domain.NewPhotoID()}},
		"editar_peca":    {"id": 999, "cores": []string{"x"}},
		"remover_peca":   {"id": 999},
		"desfazer":       {"mudanca_id": removed["mudanca_id"]},
	} {
		r := call(t, s, name, args)
		if msg := r.Content[0].(*sdk.TextContent).Text; !r.IsError || strings.Contains(msg, "não foi possível") {
			t.Errorf("%s %v: error=%v %q", name, args, r.IsError, msg)
		}
	}
	if total(nil) != "1" {
		t.Error("a refused call changed the closet")
	}
}

func TestLookTools(t *testing.T) {
	a := fakeAccess(t)
	srv := start(t, config{teamDomain: a.URL, aud: aud})
	s := connect(t, srv.URL, withHeader{"Cf-Access-Jwt-Assertion", a.token(t, a.key, nil)})
	ok := func(name string, args map[string]any) map[string]any {
		t.Helper()
		r := call(t, s, name, args)
		if r.IsError {
			t.Fatalf("%s: %s", name, r.Content[0].(*sdk.TextContent).Text)
		}
		return r.StructuredContent.(map[string]any)
	}
	ok("ajustar_so_de_camiseta", map[string]any{"graus": 17})
	ok("criar_categoria", map[string]any{"categoria": "tipo", "nome": "Casaco", "grupo": "Casacos"})
	ok("criar_categoria", map[string]any{"categoria": "ocasiao", "nome": "Jantar"})
	ok("adicionar_peca", map[string]any{"peca": "Casaco", "tipo": "Casaco", "posicao": 3, "aquece": 10})
	ok("adicionar_peca", map[string]any{"peca": "Blusa", "tipo": "Blusa"})
	saved := ok("salvar_look", map[string]any{"nome": " Jantar  frio ", "pecas": []int{1, 2}, "ocasioes": []string{"Jantar"}})["depois"].(map[string]any)
	if fmt.Sprintf("%v %v %v %v %v", saved["id"], saved["nome"], saved["serve_ate"], saved["ocasioes"], saved["pecas"]) != "1 Jantar frio 7 [Jantar] [map[id:1 peca:Casaco] map[id:2 peca:Blusa]]" {
		t.Errorf("saved = %v", saved)
	}
	edited := ok("editar_look", map[string]any{"id": 1, "observacao": "Com cinto", "pecas": []int{2, 1}})
	if before, after := edited["antes"].(map[string]any), edited["depois"].(map[string]any); before["observacao"] != "" || after["observacao"] != "Com cinto" || after["nome"] != "Jantar frio" || fmt.Sprint(after["ocasioes"]) != "[Jantar]" {
		t.Errorf("edited = %v", edited)
	}
	if !call(t, s, "remover_categoria", map[string]any{"categoria": "ocasiao", "nome": "Jantar"}).IsError {
		t.Error("removed an occasion that a look uses")
	}
	usage := func(tool, list string, i int) string {
		t.Helper()
		item := ok(tool, nil)[list].([]any)[i].(map[string]any)
		return fmt.Sprintf("%v %v", item["usos"], item["ultimo_uso"])
	}
	if got := usage("listar_looks", "looks", 0); got != "0 " {
		t.Errorf("a new look was worn: %s", got)
	}
	if worn := ok("registrar_uso", map[string]any{"dia": "2026-12-01", "look": 1}); len(worn["pecas"].([]any)) != 2 {
		t.Errorf("worn = %v", worn)
	}
	ok("registrar_uso", map[string]any{"dia": "2026-12-03", "look": 1, "pecas": []int{2}})
	if look, coat, blouse := usage("listar_looks", "looks", 0), usage("listar_pecas", "pecas", 0), usage("listar_pecas", "pecas", 1); look != "2 2026-12-03" || coat != "1 2026-12-01" || blouse != "2 2026-12-03" {
		t.Errorf("usage: look %s, coat %s, blouse %s", look, coat, blouse)
	}
	ok("remover_uso", map[string]any{"dia": "2026-12-03", "pecas": []int{2}})
	if look, blouse := usage("listar_looks", "looks", 0), usage("listar_pecas", "pecas", 1); look != "1 2026-12-01" || blouse != look {
		t.Errorf("after correcting: look %s, blouse %s", look, blouse)
	}
	for _, args := range []map[string]any{{"dia": "2026-12-01"}, {"dia": "ontem", "pecas": []int{1}}, {"dia": "2199-01-01", "pecas": []int{1}}, {"dia": "2026-12-01", "pecas": []int{1, 99}}, {"dia": "2026-12-01", "look": 9}} {
		if r := call(t, s, "registrar_uso", args); !r.IsError || strings.Contains(r.Content[0].(*sdk.TextContent).Text, "não foi possível") {
			t.Errorf("registrar_uso %v: %+v", args, r)
		}
	}
	ok("remover_peca", map[string]any{"id": 1})
	if l := ok("listar_looks", nil)["looks"].([]any)[0].(map[string]any); fmt.Sprint(l["pecas_removidas"]) != "[1]" || l["serve_ate"] != nil {
		t.Errorf("without a piece = %v", l)
	}
	ok("remover_look", map[string]any{"id": 1})
	if now, gone := ok("listar_looks", nil), ok("listar_looks", map[string]any{"removidos": true}); fmt.Sprintf("%v %v", now["total"], gone["total"]) != "0 1" {
		t.Errorf("after removing it: %v, removed: %v", now, gone)
	}
	ok("editar_look", map[string]any{"id": 1, "removido": false})
	if fmt.Sprint(ok("listar_looks", nil)["total"]) != "1" {
		t.Error("the look did not come back")
	}
	for name, args := range map[string]map[string]any{
		"salvar_look": {"nome": "X", "pecas": []int{1, 2}}, "editar_look": {"id": 1, "ocasioes": []string{"Nada"}}, "remover_look": {"id": 9},
	} {
		if r := call(t, s, name, args); !r.IsError || strings.Contains(r.Content[0].(*sdk.TextContent).Text, "não foi possível") {
			t.Errorf("%s %v: %+v", name, args, r)
		}
	}
}

func sameFields(want, got any) bool {
	for k, v := range want.(map[string]any) {
		if fmt.Sprint(got.(map[string]any)[k]) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

func TestEachUserOnlyReachesTheirCloset(t *testing.T) {
	a := fakeAccess(t)
	srv := start(t, config{teamDomain: a.URL, aud: aud, uploads: true})
	as := func(email string) *sdk.ClientSession {
		return connect(t, srv.URL, withHeader{"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"email": email, "sub": email})})
	}
	hers, his, stranger := as("ELA@example.com"), as("ele@example.com"), as("outra@example.com")
	result := func(s *sdk.ClientSession, name string, args map[string]any) map[string]any {
		t.Helper()
		r := call(t, s, name, args)
		if r.IsError {
			t.Fatalf("%s: %s", name, r.Content[0].(*sdk.TextContent).Text)
		}
		return r.StructuredContent.(map[string]any)
	}
	pic := map[string]any{"imagem_base64": base64.StdEncoding.EncodeToString(photo(t))}
	photoID := field(t, call(t, hers, "salvar_foto", pic), "foto_id")
	link := call(t, hers, "criar_link_upload", nil)
	status, attached := post(t, field(t, link, "url"), photo(t))
	if status != 201 {
		t.Fatalf("upload: %d", status)
	}
	if got := result(hers, "fotos_pendentes", nil); fmt.Sprint(got["total"]) != "2" {
		t.Errorf("before adding the piece, pending = %v", got)
	}
	saia := result(hers, "adicionar_peca", map[string]any{"peca": "Saia", "tipo": "Saia", "fotos": []string{photoID, attached}})
	hisPhoto := field(t, call(t, his, "salvar_foto", pic), "foto_id")
	if got := result(hers, "fotos_pendentes", nil); fmt.Sprint(got["total"]) != "0" {
		t.Errorf("her pending photos = %v", got)
	}
	if got := result(his, "fotos_pendentes", nil); fmt.Sprint(got["foto_ids"]) != "["+hisPhoto+"]" {
		t.Errorf("his pending photos = %v", got)
	}
	second := result(hers, "adicionar_peca", map[string]any{"peca": "Bota", "tipo": "Bota"})
	if r := call(t, his, "adicionar_peca", map[string]any{"peca": "Terno", "tipo": "Terno"}); !r.IsError || !strings.Contains(r.Content[0].(*sdk.TextContent).Text, "Blusa, Bota, Saia") {
		t.Errorf("unknown type: %+v", r)
	}
	if !call(t, his, "criar_categoria", map[string]any{"categoria": "tipo", "nome": "terno"}).IsError {
		t.Error("created a type without a group")
	}
	result(his, "criar_categoria", map[string]any{"categoria": "tipo", "nome": " terno", "grupo": "Casacos"})
	if all := result(hers, "listar_categorias", nil); fmt.Sprint(all["tipos"]) != "[Blusa Bota Saia Terno]" || len(all["temperaturas"].([]any)) != 4 || !strings.Contains(fmt.Sprint(all["grupos"]), "map[nome:Casacos tipos:[Terno]] map[nome:Meias tipos:[]]") || fmt.Sprint(all["ocasioes"]) != "[]" {
		t.Errorf("categories = %v", all)
	}
	if !call(t, his, "remover_categoria", map[string]any{"categoria": "tipo", "nome": "Saia"}).IsError {
		t.Error("removed a type that her piece uses")
	}
	result(his, "criar_categoria", map[string]any{"categoria": "ocasiao", "nome": "engano"})
	result(his, "remover_categoria", map[string]any{"categoria": "ocasiao", "nome": "Engano"})
	if all := result(his, "listar_categorias", nil); fmt.Sprint(all["ocasioes"]) != "[]" {
		t.Errorf("occasions = %v", all["ocasioes"])
	}
	result(his, "ajustar_so_de_camiseta", map[string]any{"graus": 17})
	for s, want := range map[*sdk.ClientSession]string{his: "17", hers: "0"} {
		if got := fmt.Sprint(result(s, "listar_pecas", nil)["so_de_camiseta"]); got != want {
			t.Errorf("T-shirt temperature = %s, want %s", got, want)
		}
	}
	if !call(t, his, "ajustar_so_de_camiseta", map[string]any{"graus": 40}).IsError {
		t.Error("accepted 40 °C")
	}
	terno := result(his, "adicionar_peca", map[string]any{"peca": "Terno", "tipo": "Terno"})
	if id := fmt.Sprint(terno["depois"].(map[string]any)["id"]); id != "1" {
		t.Errorf("his first piece is number %s", id)
	}

	for name, args := range map[string]map[string]any{
		"editar_peca":    {"id": 2, "peca": "X"},
		"remover_peca":   {"id": 2},
		"desfazer":       {"mudanca_id": second["mudanca_id"]},
		"ver_foto":       {"foto_id": photoID},
		"adicionar_peca": {"peca": "X", "tipo": "Saia", "fotos": []string{photoID}},
	} {
		if !call(t, his, name, args).IsError {
			t.Errorf("he reached her closet with %s %v", name, args)
		}
	}
	if !call(t, his, "editar_peca", map[string]any{"id": 1, "adicionar_fotos": []string{photoID}}).IsError {
		t.Error("he used her photo")
	}
	result(hers, "registrar_uso", map[string]any{"dia": "2026-12-01", "pecas": []int{1}})
	result(hers, "salvar_look", map[string]any{"nome": "Dela", "pecas": []int{1, 2}})
	if got := result(his, "listar_looks", nil); fmt.Sprint(got["total"]) != "0" {
		t.Errorf("he sees her looks: %v", got)
	}
	for name, args := range map[string]map[string]any{
		"salvar_look": {"nome": "X", "pecas": []int{1, 2}}, "editar_look": {"id": 1, "nome": "X"}, "remover_look": {"id": 1},
		"registrar_uso": {"dia": "2026-12-01", "pecas": []int{2}}, "remover_uso": {"dia": "2026-12-01", "pecas": []int{1}},
	} {
		if !call(t, his, name, args).IsError {
			t.Errorf("he reached her looks with %s", name)
		}
	}
	result(his, "remover_peca", map[string]any{"id": 1})
	if h := result(his, "historico", nil)["mudancas"].([]any); len(h) != 2 {
		t.Errorf("he sees %d changes, want 2", len(h))
	}
	if h := result(hers, "historico", map[string]any{"id": 1})["mudancas"].([]any); len(h) != 1 {
		t.Errorf("her piece 1 has %d changes, want 1", len(h))
	}
	if list := result(hers, "listar_pecas", nil); fmt.Sprint(list["total"]) != "2" || !sameFields(saia["depois"], list["pecas"].([]any)[0]) || fmt.Sprintf("%v", list["pecas"].([]any)[0].(map[string]any)["usos"]) != "1" {
		t.Errorf("her closet changed: %v", list)
	}

	for name, args := range map[string]map[string]any{
		"ping": nil, "fotos_pendentes": nil, "listar_categorias": nil, "criar_categoria": {"categoria": "cor", "nome": "Roxo"}, "remover_categoria": {"categoria": "cor", "nome": "Verde"}, "listar_pecas": nil, "historico": nil, "criar_link_upload": nil, "salvar_foto": pic, "ver_foto": {"foto_id": photoID},
		"adicionar_peca": {"peca": "X", "tipo": "X"}, "editar_peca": {"id": 1, "peca": "X"}, "remover_peca": {"id": 1}, "desfazer": {"mudanca_id": 1}, "ajustar_so_de_camiseta": {"graus": 20},
		"listar_looks": nil, "salvar_look": {"nome": "X", "pecas": []int{1, 2}}, "editar_look": {"id": 1, "nome": "X"}, "remover_look": {"id": 1},
		"registrar_uso": {"dia": "2026-12-01", "pecas": []int{1}}, "remover_uso": {"dia": "2026-12-01", "pecas": []int{1}},
	} {
		if r := call(t, stranger, name, args); !r.IsError || !strings.Contains(r.Content[0].(*sdk.TextContent).Text, domain.ErrNoCloset.Error()) {
			t.Errorf("someone without a closet used %s: %+v", name, r)
		}
	}
}

func TestManage(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) (string, error) {
		var b bytes.Buffer
		err := manage(&b, dir, args)
		return b.String(), err
	}
	for _, args := range [][]string{{"create", "casa", "Closet da casa"}, {"rename", "casa", "praia", "Closet da praia"}, {"tshirt", "praia", "17"}, {"family", "praia", " Casa "}, {"assign", "A@x.y", "praia"}} {
		if _, err := run(args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if out, err := run("list"); err != nil || out != "/praia\tCloset da praia\tCasa\n" {
		t.Errorf("list = %q, %v", out, err)
	}
	for _, args := range [][]string{{"x"}, {"create", "a"}, {"create", "static", "X"}, {"create", "A b", "X"}, {"create", "b", " "}, {"create", "praia", "X"},
		{"assign", "a@x.y", "casa"}, {"assign", "sem-arroba", "praia"}, {"rename", "casa", "b", "B"}, {"tshirt", "praia", "40"}, {"tshirt", "praia", "x"}, {"tshirt", "casa", "17"}, {"family", "casa", "X"}} {
		if _, err := run(args...); err == nil {
			t.Errorf("%v: accepted", args)
		}
	}
}

func post(t *testing.T, url string, content []byte) (status int, photoID string) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	p, _ := mw.CreateFormFile("foto", "x.jpg")
	p.Write(content)
	mw.Close()
	resp, err := http.Post(url, mw.FormDataContentType(), &b)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got map[string]string
	json.NewDecoder(resp.Body).Decode(&got)
	return resp.StatusCode, got["foto_id"]
}

func TestUploadLinks(t *testing.T) {
	a := fakeAccess(t)
	hdr := withHeader{"Cf-Access-Jwt-Assertion", a.token(t, a.key, nil)}

	off := start(t, config{teamDomain: a.URL, aud: aud})
	if got, _ := post(t, off.URL+"/upload/"+domain.NewPhotoID(), photo(t)); got != 404 {
		t.Errorf("disabled: status %d", got)
	}
	if text := connect(t, off.URL, hdr).InitializeResult().Instructions; strings.Contains(text, "criar_link_upload") {
		t.Error("disabled: the instructions mention the link")
	}

	srv := start(t, config{teamDomain: a.URL, aud: aud, uploads: true})
	s := connect(t, srv.URL, hdr)
	if text := s.InitializeResult().Instructions; !strings.Contains(text, "criar_link_upload") || strings.Contains(text, "não chega a este servidor") {
		t.Errorf("instructions = %s", text)
	}
	url := field(t, call(t, s, "criar_link_upload", nil), "url")

	if got, _ := post(t, srv.URL+"/upload/"+domain.NewPhotoID(), photo(t)); got != 404 {
		t.Errorf("made-up link: status %d", got)
	}
	if got, id := post(t, url, []byte("not a photo")); got != 400 || id != "" {
		t.Errorf("not a photo: status %d, id %q", got, id)
	}
	seen := map[string]bool{}
	for range 30 {
		got, id := post(t, url, photo(t))
		if got != 201 || seen[id] || call(t, s, "ver_foto", map[string]any{"foto_id": id}).IsError {
			t.Fatalf("photo %d: status %d, id %q", len(seen)+1, got, id)
		}
		seen[id] = true
	}
	if got, _ := post(t, url, photo(t)); got != 404 {
		t.Errorf("one photo too many: status %d", got)
	}
}

func TestSiteLogin(t *testing.T) {
	a := fakeAccess(t)
	who := siteLogin(t.Context(), config{teamDomain: a.URL, aud: "aud-do-agente", siteAud: aud})
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	for name, tc := range map[string]struct{ header, value, want string }{
		"valid":            {"Cf-Access-Jwt-Assertion", a.token(t, a.key, nil), "ela@example.com"},
		"missing":          {"X", "", ""},
		"expired":          {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}), ""},
		"the agent's":      {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"aud": []string{"aud-do-agente"}}), ""},
		"forged signature": {"Cf-Access-Jwt-Assertion", a.token(t, other, nil), ""},
		"service token":    {"Cf-Access-Jwt-Assertion", a.token(t, a.key, map[string]any{"email": nil}), ""},
		"just an email":    {"Cf-Access-Authenticated-User-Email", "ela@example.com", ""},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set(tc.header, tc.value)
		if got, err := who(r); got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

func TestFamiliesSeeEachOtherOnTheSite(t *testing.T) {
	db, err := sqlite.Open(t.TempDir() + "/closet.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	album, err := photos.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer album.Close()
	closets, ctx := usecase.NewClosets(db, album), t.Context()
	photoOf := map[string]string{}
	for slug, family := range map[string]string{"ana": "Casa", "beto": "Casa", "caio": "Outra", "duda": "", "eva": ""} {
		if err := errors.Join(closets.Create(ctx, slug, "Closet "+slug), closets.Assign(ctx, slug+"@x.y", slug), closets.SetFamily(ctx, slug, family)); err != nil {
			t.Fatal(err)
		}
		c, err := closets.At(ctx, slug)
		if err != nil {
			t.Fatal(err)
		}
		id := domain.NewPhotoID()
		if err := c.SavePhoto(id, photo(t)); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Add(ctx, "x", domain.Piece{Name: "Peça", Photos: []string{id}}); err != nil {
			t.Fatal(err)
		}
		photoOf[slug] = id
	}
	h, err := web.NewHandler(closets, func(r *http.Request) (string, error) { return r.Header.Get("X-Test"), nil }, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	get := func(who, url string) *httptest.ResponseRecorder {
		w, r := httptest.NewRecorder(), httptest.NewRequest("GET", url, nil)
		r.Header.Set("X-Test", who+"@x.y")
		h.ServeHTTP(w, r)
		return w
	}
	check := func(sees map[string]string) {
		t.Helper()
		for who, seen := range sees {
			list, home := get(who, "/?lista").Body.String(), get(who, "/"+who+"/").Body.String()
			for slug, id := range photoOf {
				may, want := strings.Contains(seen, slug), 404
				if may {
					want = 200
				}
				for _, url := range []string{"/" + slug + "/", "/" + slug + "/pecas/1", "/" + slug + "/fotos/" + id + ".jpg"} {
					if code := get(who, url).Code; code != want {
						t.Errorf("%s at %s = %d, want %d", who, url, code, want)
					}
				}
				if strings.Contains(list, "Closet "+slug) != may || !may && strings.Contains(home, slug) {
					t.Errorf("%s: wrong list or menu about %s", who, slug)
				}
			}
			if code := get(who, "/"+who+"/fotos/"+photoOf["caio"]+".jpg").Code; who != "caio" && code != 404 {
				t.Errorf("%s got another family's photo from their own closet: %d", who, code)
			}
		}
	}
	check(map[string]string{"ana": "ana beto", "beto": "ana beto", "caio": "caio", "duda": "duda", "eva": "eva"})
	if err := closets.SetFamily(ctx, "beto", ""); err != nil {
		t.Fatal(err)
	}
	check(map[string]string{"ana": "ana", "beto": "beto"})
}

func TestConfigFailsClosed(t *testing.T) {
	env := func(kv ...string) func(string) string {
		return func(k string) string {
			for i := 0; i < len(kv); i += 2 {
				if kv[i] == k {
					return kv[i+1]
				}
			}
			return ""
		}
	}
	bad := map[string]func(string) string{
		"nothing set":        env(),
		"no aud":             env("CLOSET_ACCESS_TEAM_DOMAIN", "https://t.cloudflareaccess.com", "CLOSET_SITE_ACCESS_AUD", "y"),
		"no site aud":        env("CLOSET_ACCESS_TEAM_DOMAIN", "https://t.cloudflareaccess.com", "CLOSET_ACCESS_AUD", "x"),
		"plain http":         env("CLOSET_ACCESS_TEAM_DOMAIN", "http://t.cloudflareaccess.com", "CLOSET_ACCESS_AUD", "x", "CLOSET_SITE_ACCESS_AUD", "y"),
		"open to everyone":   env("CLOSET_INSECURE_NO_AUTH", "1", "CLOSET_MCP_ADDR", ":8081"),
		"open to everyone 2": env("CLOSET_INSECURE_NO_AUTH", "1", "CLOSET_MCP_ADDR", "0.0.0.0:8081"),
		"open site":          env("CLOSET_INSECURE_NO_AUTH", "1", "CLOSET_SITE_ADDR", ":8080"),
	}
	for name, get := range bad {
		if _, err := loadConfig(get); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, get := range []func(string) string{env("CLOSET_INSECURE_NO_AUTH", "1"),
		env("CLOSET_ACCESS_TEAM_DOMAIN", "https://t.cloudflareaccess.com", "CLOSET_ACCESS_AUD", "x", "CLOSET_SITE_ACCESS_AUD", "y")} {
		if _, err := loadConfig(get); err != nil {
			t.Error(err)
		}
	}
}
