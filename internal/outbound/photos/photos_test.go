package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

// leftRed is w x h with a red left half and a blue right half.
func leftRed(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{B: 255, A: 255}
			if x < w/2 {
				c = color.RGBA{R: 255, A: 255}
			}
			m.Set(x, y, c)
		}
	}
	return m
}

func jpegWithExif(t *testing.T, m image.Image, orientation uint16) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, m, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01")
	tiff = binary.BigEndian.AppendUint16(tiff, orientation)
	tiff = append(tiff, 0, 0, 0, 0, 0, 0)
	seg := append([]byte("Exif\x00\x00"), tiff...)
	seg = append(seg, "GPS-SECRET"...)
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(seg)+2))
	return append(append(out, seg...), buf.Bytes()[2:]...)
}

func open(t *testing.T) domain.Photos {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return openAlbum(t, s, 1)
}

func openAlbum(t *testing.T, s *Store, closetID int64) domain.Photos {
	t.Helper()
	a, err := s.Album(closetID)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAlbumsDontMix(t *testing.T) {
	dir, old, id := t.TempDir(), domain.NewPhotoID(), domain.NewPhotoID()
	// From before there were albums; anything else stays where it is.
	for name, content := range map[string]string{old + ".jpg": "old", "notes.jpg": "x"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 { // the second time there is nothing left to move
		s, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		one, two := openAlbum(t, s, 1), openAlbum(t, s, 2)
		if b, err := one.Load(old); err != nil || string(b) != "old" {
			t.Errorf("the first closet lost its photo: %q, %v", b, err)
		}
		if err := two.Save(id, jpegWithExif(t, leftRed(20, 10), 1)); err != nil {
			t.Fatal(err)
		}
		if err := two.Check(id); err != nil {
			t.Error(err)
		}
		_, err1 := one.Load(id)
		if err2, err3 := one.Check(id), two.Check(old); !errors.Is(err1, domain.ErrPhotoNotFound) || !errors.Is(err2, domain.ErrPhotoNotFound) || !errors.Is(err3, domain.ErrPhotoNotFound) {
			t.Errorf("reached the other closet's photo: %v, %v, %v", err1, err2, err3)
		}
		s.Close()
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.jpg")); err != nil {
		t.Error(err)
	}
}

func TestSaveShrinksRotatesAndDropsMetadata(t *testing.T) {
	s, id := open(t), domain.NewPhotoID()
	if err := s.Save(id, jpegWithExif(t, leftRed(2000, 1000), 6)); err != nil {
		t.Fatal(err)
	}
	b, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("GPS-SECRET")) || bytes.Contains(b, []byte("Exif")) {
		t.Error("metadata survived")
	}
	m, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Bounds().Size(); got != image.Pt(640, 1280) {
		t.Fatalf("size = %v, want 640x1280", got)
	}
	// Orientation 6 turns the picture clockwise: left becomes top.
	if r, _, b, _ := m.At(320, 100).RGBA(); r < b {
		t.Error("top should be red")
	}
	if r, _, b, _ := m.At(320, 1180).RGBA(); r > b {
		t.Error("bottom should be blue")
	}
}

func TestOrient(t *testing.T) {
	// Where the source's top-left pixel of a 3x2 image ends up.
	want := map[int]image.Point{1: {0, 0}, 2: {2, 0}, 3: {2, 1}, 4: {0, 1}, 5: {0, 0}, 6: {1, 0}, 7: {1, 2}, 8: {0, 2}}
	for o, p := range want {
		src := image.NewRGBA(image.Rect(0, 0, 3, 2))
		src.Set(0, 0, color.White)
		if r, _, _, _ := orient(src, o).At(p.X, p.Y).RGBA(); r != 0xFFFF {
			t.Errorf("orientation %d: pixel not at %v", o, p)
		}
	}
}

func TestSaveRejects(t *testing.T) {
	s := open(t)
	for name, tc := range map[string]struct {
		raw  []byte
		want error
	}{
		"text":      {[]byte("oi"), domain.ErrPhotoUnsupported},
		"empty":     {nil, domain.ErrPhotoUnsupported},
		"html":      {[]byte("<html><script>"), domain.ErrPhotoUnsupported},
		"truncated": {[]byte{0xFF, 0xD8, 0xFF, 0xE1, 0xFF}, domain.ErrPhotoUnsupported},
		"too big":   {make([]byte, domain.MaxPhotoBytes+1), domain.ErrPhotoTooLarge},
	} {
		if err := s.Save(domain.NewPhotoID(), tc.raw); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
	for _, size := range [][2]uint32{{60000, 60000}, {1, 50_000_000}, {50_000_000, 1}, {16385, 1}} {
		if err := s.Save(domain.NewPhotoID(), pngClaiming(t, size[0], size[1])); !errors.Is(err, domain.ErrPhotoTooLarge) {
			t.Errorf("%dx%d: err = %v, want ErrPhotoTooLarge", size[0], size[1], err)
		}
	}
}

// pngClaiming returns a tiny PNG whose header declares the given size.
func pngClaiming(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	binary.BigEndian.PutUint32(b[16:], w)
	binary.BigEndian.PutUint32(b[20:], h)
	// The decoder checks the header chunk's checksum before its size.
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return b
}

func TestIDsCantEscapeTheDirectory(t *testing.T) {
	s := open(t)
	for _, id := range []string{"", "../x", "a/b", "ABCDEF", domain.NewPhotoID() + "/.."} {
		if _, err := s.Load(id); !errors.Is(err, domain.ErrPhotoNotFound) {
			t.Errorf("Load(%q) = %v", id, err)
		}
		if err := s.Save(id, nil); !errors.Is(err, domain.ErrPhotoNotFound) {
			t.Errorf("Save(%q) = %v", id, err)
		}
	}
}

func FuzzOrientation(f *testing.F) {
	f.Add([]byte("\xff\xd8\xff\xe1\x00\x10Exif\x00\x00MM\x00\x2a\xff\xff\xff\xff"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if o := orientation(b); o < 1 || o > 8 {
			t.Fatal(o)
		}
	})
}
