// Package photos validates, normalizes and stores clothing photos.
package photos

import (
	"bytes"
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
	"strconv"
	"strings"
	"sync"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"golang.org/x/image/draw"
)

const (
	maxPixels = 50_000_000
	// Scaling buffers source height x output width, so a very long, thin image
	// would use gigabytes even within maxPixels.
	maxDimension = 16384
	maxSide      = 1280
	jpegQuality  = 85
)

var validID = regexp.MustCompile(`^[0-9a-f]{32}$`)

var (
	_ domain.Albums = (*Store)(nil)
	_ domain.Photos = album{}
)

// Store keeps photos as JPEG files, in one directory per closet.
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
	s := &Store{root: root}
	if err := s.adoptLoose(); err != nil {
		root.Close()
		return nil, err
	}
	return s, nil
}

// adoptLoose moves the photos from before there were several closets to the
// first one.
func (s *Store) adoptLoose() error {
	files, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return err
	}
	for _, f := range files {
		id, isPhoto := strings.CutSuffix(f.Name(), ".jpg")
		if !isPhoto || !validID.MatchString(id) {
			continue
		}
		if err := s.root.MkdirAll("1", 0o750); err != nil {
			return err
		}
		if err := s.root.Rename(f.Name(), "1/"+f.Name()); err != nil {
			return err
		}
	}
	return nil
}

// Album returns the photos of one closet.
func (s *Store) Album(closetID int64) (domain.Photos, error) {
	dir := strconv.FormatInt(closetID, 10)
	return album{s, dir + "/"}, s.root.MkdirAll(dir, 0o750)
}

type album struct {
	*Store
	dir string
}

func (s *Store) Close() error { return s.root.Close() }

// Save normalizes raw and stores it under id. Re-encoding drops all metadata,
// including the GPS position phones embed.
func (s album) Save(id string, raw []byte) error {
	if !validID.MatchString(id) {
		return domain.ErrPhotoNotFound
	}
	s.decode.Lock()
	defer s.decode.Unlock()
	out, err := normalize(raw)
	if err != nil {
		return err
	}
	// Write then rename, so a crash can't leave a half-written photo.
	tmp := s.dir + id + ".tmp"
	if err := s.root.WriteFile(tmp, out, 0o640); err != nil {
		return err
	}
	if err := s.root.Rename(tmp, s.dir+id+".jpg"); err != nil {
		s.root.Remove(tmp)
		return err
	}
	return nil
}

// Load returns the stored JPEG.
func (s album) Load(id string) ([]byte, error) {
	if !validID.MatchString(id) {
		return nil, domain.ErrPhotoNotFound
	}
	b, err := s.root.ReadFile(s.dir + id + ".jpg")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, domain.ErrPhotoNotFound
	}
	return b, err
}

// Check returns ErrPhotoNotFound unless a photo is stored under id.
func (s album) Check(id string) error {
	if !validID.MatchString(id) {
		return domain.ErrPhotoNotFound
	}
	_, err := s.root.Stat(s.dir + id + ".jpg")
	if errors.Is(err, fs.ErrNotExist) {
		return domain.ErrPhotoNotFound
	}
	return err
}

func normalize(raw []byte) ([]byte, error) {
	if len(raw) > domain.MaxPhotoBytes {
		return nil, domain.ErrPhotoTooLarge
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png":
	default:
		return nil, domain.ErrPhotoUnsupported
	}
	// Check the declared size before decoding, against decompression bombs.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", domain.ErrPhotoUnsupported, err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxDimension || cfg.Height > maxDimension ||
		cfg.Width > maxPixels/cfg.Height {
		return nil, domain.ErrPhotoTooLarge
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", domain.ErrPhotoUnsupported, err)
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
