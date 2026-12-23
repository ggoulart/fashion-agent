package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

const MaxPhotoBytes = 15 << 20

var (
	ErrPhotoUnsupported = errors.New("formato não aceito: envie JPEG ou PNG")
	ErrPhotoTooLarge    = errors.New("imagem grande demais")
	ErrPhotoNotFound    = errors.New("foto não encontrada")
)

func NewPhotoID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
