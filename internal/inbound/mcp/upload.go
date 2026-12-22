package mcp

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

const (
	uploadTTL        = 5 * time.Minute
	maxPendingUpload = 20
)

type uploadLink struct {
	URL    string `json:"url"`
	FotoID string `json:"foto_id" jsonschema:"use em ver_foto depois do envio"`
}

type ticket struct {
	photoID string
	expires time.Time
}

// Uploads accepts photos through one-time links. Its routes sit outside the
// Access login, so the unguessable link is the only credential.
type Uploads struct {
	baseURL string
	closet  *domain.Closet
	log     *slog.Logger
	now     func() time.Time

	mu      sync.Mutex
	tickets map[string]ticket
}

func NewUploads(baseURL string, closet *domain.Closet, log *slog.Logger) *Uploads {
	return &Uploads{baseURL: trimSlash(baseURL), closet: closet, log: log, now: time.Now, tickets: map[string]ticket{}}
}

func (u *Uploads) create() (uploadLink, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for k, t := range u.tickets {
		if u.now().After(t.expires) {
			delete(u.tickets, k)
		}
	}
	if len(u.tickets) >= maxPendingUpload {
		return uploadLink{}, errors.New("muitos links abertos; tente de novo em alguns minutos")
	}
	token, id := rand.Text(), domain.NewPhotoID()
	u.tickets[token] = ticket{photoID: id, expires: u.now().Add(uploadTTL)}
	return uploadLink{URL: u.baseURL + "/upload/" + token, FotoID: id}, nil
}

func (u *Uploads) valid(token string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	t, ok := u.tickets[token]
	return ok && u.now().Before(t.expires)
}

// take removes the ticket so that two concurrent uploads can't both use it.
func (u *Uploads) take(token string) (ticket, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	t, ok := u.tickets[token]
	delete(u.tickets, token)
	return t, ok && u.now().Before(t.expires)
}

func (u *Uploads) giveBack(token string, t ticket) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.tickets[token] = t
}

func (u *Uploads) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /upload/{token}", u.form)
	mux.HandleFunc("POST /upload/{token}", u.receive)
}

var uploadPage = template.Must(template.New("").Parse(`<!doctype html><html lang="pt-BR"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>Closet</title>
<style>body{font:18px system-ui;margin:2rem auto;max-width:26rem;padding:0 1rem}input,button{font:inherit;margin:.5rem 0;width:100%}button{padding:.8rem}</style>
<h1>Closet</h1><p>{{.Message}}</p>
{{if .Form}}<form method="post" enctype="multipart/form-data"><input type="file" name="foto" accept="image/jpeg,image/png" required><button>Enviar foto</button></form>{{end}}`))

func (u *Uploads) reply(w http.ResponseWriter, r *http.Request, status int, msg, id string, form bool) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		w.WriteHeader(status)
		uploadPage.Execute(w, map[string]any{"Message": msg, "Form": form})
		return
	}
	h.Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"mensagem": msg, "foto_id": id})
}

const badLink = "Link inválido ou vencido. Peça outro ao Claude."

func (u *Uploads) form(w http.ResponseWriter, r *http.Request) {
	if !u.valid(r.PathValue("token")) {
		u.reply(w, r, http.StatusNotFound, badLink, "", false)
		return
	}
	u.reply(w, r, http.StatusOK, "Escolha a foto da peça.", "", true)
}

func (u *Uploads) receive(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	// Claim the link before reading the body: strangers can't make us buffer.
	t, ok := u.take(token)
	if !ok {
		u.reply(w, r, http.StatusNotFound, badLink, "", false)
		return
	}
	raw, err := readPhoto(w, r)
	if err == nil {
		err = u.closet.SavePhoto(t.photoID, raw)
	}
	if err != nil {
		u.giveBack(token, t)
		u.reply(w, r, http.StatusBadRequest, "Não deu certo: "+publicError(u.log, err).Error(), "", true)
		return
	}
	u.reply(w, r, http.StatusCreated, "Foto recebida! Volte à conversa com o Claude.", t.photoID, false)
}

func readPhoto(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxPhotoBytes+64<<10)
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, domain.ErrPhotoUnsupported
	}
	for {
		part, err := mr.NextPart()
		if err != nil {
			return nil, domain.ErrPhotoUnsupported
		}
		if part.FormName() != "foto" {
			continue
		}
		raw, err := io.ReadAll(part)
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return nil, domain.ErrPhotoTooLarge
		}
		if err != nil {
			return nil, domain.ErrPhotoUnsupported
		}
		return raw, nil
	}
}
