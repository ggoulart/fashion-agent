package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// MaxPhotoBytes is the largest encoded image accepted.
const MaxPhotoBytes = 15 << 20

var (
	ErrPhotoUnsupported = errors.New("formato não aceito: envie JPEG ou PNG")
	ErrPhotoTooLarge    = errors.New("imagem grande demais")
	ErrPhotoNotFound    = errors.New("foto não encontrada")
)

// NewPhotoID returns an unguessable photo ID: 32 hex digits.
func NewPhotoID() string {
	b := make([]byte, 16)
	rand.Read(b) // never fails
	return hex.EncodeToString(b)
}
