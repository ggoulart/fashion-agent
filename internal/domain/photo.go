package domain

import (
	"crypto/rand"
	"encoding/hex"
)

const MaxPhotoBytes = 15 << 20

var (
	ErrPhotoUnsupported = UserError("formato não aceito: envie JPEG ou PNG")
	ErrPhotoTooLarge    = UserError("imagem grande demais")
	ErrPhotoNotFound    = UserError("foto não encontrada")
)

func NewPhotoID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
