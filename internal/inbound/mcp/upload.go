package mcp

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"sync"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

const (
	uploadTTL     = 10 * time.Minute
	photosPerLink = 30
	maxLinks      = 20
)

var (
	errBadLink      = domain.UserError("link inválido, vencido ou já usado em todas as fotos: peça outro com create_upload_link")
	errTooManyLinks = domain.UserError("muitos links abertos; tente de novo em alguns minutos")
)

type uploadLink struct {
	URL   string `json:"url"`
	Limit int    `json:"limit" jsonschema:"how many photos the link takes"`
}

type ticket struct {
	closet  *usecase.Closet
	left    int
	expires time.Time
}

// Uploads accepts photos through short-lived links. Its route sits outside
// the Access login, so the unguessable link is the only credential.
type Uploads struct {
	baseURL string
	log     *slog.Logger
	now     func() time.Time

	mu      sync.Mutex
	tickets map[string]*ticket
}

func NewUploads(baseURL string, log *slog.Logger) *Uploads {
	return &Uploads{baseURL: trimSlash(baseURL), log: log, now: time.Now, tickets: map[string]*ticket{}}
}

func (u *Uploads) create(closet *usecase.Closet) (uploadLink, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	maps.DeleteFunc(u.tickets, func(_ string, t *ticket) bool { return !u.now().Before(t.expires) })
	if len(u.tickets) >= maxLinks {
		return uploadLink{}, errTooManyLinks
	}
	token := rand.Text()
	u.tickets[token] = &ticket{closet: closet, left: photosPerLink, expires: u.now().Add(uploadTTL)}
	return uploadLink{URL: u.baseURL + "/upload/" + token, Limit: photosPerLink}, nil
}

func (u *Uploads) take(token string) (*ticket, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	t := u.tickets[token]
	if t == nil || t.left == 0 || !u.now().Before(t.expires) {
		return nil, errBadLink
	}
	t.left--
	return t, nil
}

func (u *Uploads) giveBack(t *ticket) {
	u.mu.Lock()
	defer u.mu.Unlock()
	t.left++
}

func (u *Uploads) Routes(mux *http.ServeMux) { mux.HandleFunc("POST /upload/{token}", u.receive) }

func (u *Uploads) receive(w http.ResponseWriter, r *http.Request) {
	// Claim the link before reading the body: strangers can't make us buffer.
	t, err := u.take(r.PathValue("token"))
	if err != nil {
		reply(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	id, err := saveUpload(t.closet, w, r)
	if err != nil {
		u.giveBack(t)
		reply(w, http.StatusBadRequest, map[string]string{"error": publicError(u.log, err).Error()})
		return
	}
	reply(w, http.StatusCreated, photoRef{PhotoID: id})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func saveUpload(closet *usecase.Closet, w http.ResponseWriter, r *http.Request) (string, error) {
	raw, err := readPhoto(w, r)
	if err != nil {
		return "", err
	}
	id := domain.NewPhotoID()
	return id, closet.SavePhoto(id, raw)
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
		if part.FormName() != "photo" {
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
