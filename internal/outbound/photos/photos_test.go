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
	"slices"
	"testing"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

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

func open(t *testing.T) usecase.Photos {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s.Album(1)
}

func TestAlbumsDontMix(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	one, two, id := s.Album(1), s.Album(2), domain.NewPhotoID()
	if err := two.Save(id, jpegWithExif(t, leftRed(20, 10), 1)); err != nil {
		t.Fatal(err)
	}
	if err := two.Check(id); err != nil {
		t.Error(err)
	}
	if _, err := one.Load(id); !errors.Is(err, domain.ErrPhotoNotFound) {
		t.Errorf("loaded the other closet's photo: %v", err)
	}
	if err := one.Check(id); !errors.Is(err, domain.ErrPhotoNotFound) {
		t.Errorf("found the other closet's photo: %v", err)
	}
}

func TestOldestFirst(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, want := s.Album(1), []string{}
	for i := range 3 {
		id := domain.NewPhotoID()
		if err := a.Save(id, jpegWithExif(t, leftRed(20, 10), 1)); err != nil {
			t.Fatal(err)
		}
		when := time.Unix(int64(1e9-i), 0)
		if err := s.root.Chtimes("1/"+id+".jpg", when, when); err != nil {
			t.Fatal(err)
		}
		want = append([]string{id}, want...)
	}
	if err := s.root.WriteFile("1/notes.txt", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := a.OldestFirst(); err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	if got, err := s.Album(2).OldestFirst(); err != nil || len(got) != 0 {
		t.Errorf("empty album: %v, %v", got, err)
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
