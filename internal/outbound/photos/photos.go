package photos

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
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
	_ usecase.Albums = (*Store)(nil)
	_ usecase.Photos = album{}
)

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

func (s *Store) Album(closetID int64) usecase.Photos {
	return album{s, strconv.FormatInt(closetID, 10)}
}

type album struct {
	*Store
	dir string
}

func (s album) file(id string) string { return s.dir + "/" + id + ".jpg" }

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
	if err := s.root.MkdirAll(s.dir, 0o750); err != nil {
		return err
	}
	tmp := s.dir + "/" + id + ".tmp"
	if err := s.root.WriteFile(tmp, out, 0o640); err != nil {
		return err
	}
	if err := s.root.Rename(tmp, s.file(id)); err != nil {
		s.root.Remove(tmp)
		return err
	}
	return nil
}

func (s album) Load(id string) ([]byte, error) {
	if !validID.MatchString(id) {
		return nil, domain.ErrPhotoNotFound
	}
	b, err := s.root.ReadFile(s.file(id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, domain.ErrPhotoNotFound
	}
	return b, err
}

func (s album) Check(id string) error {
	if !validID.MatchString(id) {
		return domain.ErrPhotoNotFound
	}
	_, err := s.root.Stat(s.file(id))
	if errors.Is(err, fs.ErrNotExist) {
		return domain.ErrPhotoNotFound
	}
	return err
}

func (s album) OldestFirst() ([]string, error) {
	files, err := fs.ReadDir(s.root.FS(), s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	} else if err != nil {
		return nil, err
	}
	saved, ids := map[string]time.Time{}, []string{}
	for _, f := range files {
		id, isPhoto := strings.CutSuffix(f.Name(), ".jpg")
		if !isPhoto || !validID.MatchString(id) {
			continue
		}
		info, err := f.Info()
		if err != nil {
			return nil, err
		}
		saved[id], ids = info.ModTime(), append(ids, id)
	}
	slices.SortStableFunc(ids, func(a, b string) int { return saved[a].Compare(saved[b]) })
	return ids, nil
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
