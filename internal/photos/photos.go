// Package photos validates, normalizes and stores clothing photos.
package photos

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // register the PNG decoder
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"sync"

	"golang.org/x/image/draw"
)

const (
	// MaxUploadBytes is the largest encoded image accepted.
	MaxUploadBytes = 15 << 20
	maxPixels      = 50_000_000
	// Scaling buffers source height x output width, so a very long, thin image
	// would use gigabytes even within maxPixels.
	maxDimension = 16384
	maxSide      = 1280
	jpegQuality  = 85
)

var (
	ErrUnsupported = errors.New("formato não aceito: envie JPEG ou PNG")
	ErrTooLarge    = errors.New("imagem grande demais")
	ErrNotFound    = errors.New("foto não encontrada")

	validID = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// Store keeps photos as JPEG files in a single directory.
type Store struct {
	root *os.Root
	// Decoding a phone photo takes hundreds of MB; do one at a time.
	decode sync.Mutex
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func (s *Store) Close() error { return s.root.Close() }

// NewID returns an unguessable photo ID.
func NewID() string {
	b := make([]byte, 16)
	rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

// Save normalizes raw and stores it under id. Re-encoding drops all metadata,
// including the GPS position phones embed.
func (s *Store) Save(id string, raw []byte) error {
	if !validID.MatchString(id) {
		return ErrNotFound
	}
	s.decode.Lock()
	defer s.decode.Unlock()
	out, err := normalize(raw)
	if err != nil {
		return err
	}
	// Write then rename, so a crash can't leave a half-written photo.
	tmp := id + ".tmp"
	if err := s.root.WriteFile(tmp, out, 0o640); err != nil {
		return err
	}
	if err := s.root.Rename(tmp, id+".jpg"); err != nil {
		s.root.Remove(tmp)
		return err
	}
	return nil
}

// Load returns the stored JPEG.
func (s *Store) Load(id string) ([]byte, error) {
	if !validID.MatchString(id) {
		return nil, ErrNotFound
	}
	b, err := s.root.ReadFile(id + ".jpg")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return b, err
}

func normalize(raw []byte) ([]byte, error) {
	if len(raw) > MaxUploadBytes {
		return nil, ErrTooLarge
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png":
	default:
		return nil, ErrUnsupported
	}
	// Check the declared size before decoding, against decompression bombs.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrUnsupported, err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxDimension || cfg.Height > maxDimension ||
		cfg.Width > maxPixels/cfg.Height {
		return nil, ErrTooLarge
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrUnsupported, err)
	}

	w, h := cfg.Width, cfg.Height
	if side := max(w, h); side > maxSide {
		w, h = max(1, w*maxSide/side), max(1, h*maxSide/side)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, orient(dst, orientation(raw)), &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
