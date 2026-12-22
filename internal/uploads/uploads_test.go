package uploads

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pngBytes(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, 1))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSave(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	img := pngBytes(t, 3)

	u1, created, err := s.save("projects", "a.png", bytes.NewReader(img))
	if err != nil || !created {
		t.Fatal(err, created)
	}
	if !strings.HasPrefix(u1, "/uploads/projects/") || !strings.HasSuffix(u1, ".png") {
		t.Fatalf("url = %q", u1)
	}
	u2, created, err := s.save("projects", "renamed.jpg", bytes.NewReader(img))
	if err != nil || u2 != u1 || created {
		t.Fatalf("same content should dedupe: %q vs %q (%v)", u2, u1, err)
	}
	got, err := os.ReadFile(filepath.Join(s.Dir, strings.TrimPrefix(u1, Prefix)))
	if err != nil || !bytes.Equal(got, img) {
		t.Fatalf("stored file differs (%v)", err)
	}
	entries, _ := os.ReadDir(filepath.Join(s.Dir, "projects"))
	if len(entries) != 1 {
		t.Errorf("want 1 file (no temp leftovers), got %d", len(entries))
	}

	avif := append([]byte{0, 0, 0, 0x1c}, []byte("ftypavif\x00\x00\x00\x00")...)
	if u, _, err := s.save("shelf", "x.avif", bytes.NewReader(avif)); err != nil || !strings.HasSuffix(u, ".avif") {
		t.Errorf("avif: %q, %v", u, err)
	}

	for name, data := range map[string][]byte{
		"text":  []byte("hello, not an image"),
		"svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"html":  []byte("<!DOCTYPE html><html></html>"),
		"empty": nil,
		"big":   append(pngBytes(t, 1), make([]byte, MaxFile)...),
	} {
		if _, _, err := s.save("projects", name, bytes.NewReader(data)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", name, err)
		}
	}
	entries, _ = os.ReadDir(filepath.Join(s.Dir, "projects"))
	if len(entries) != 1 {
		t.Errorf("rejected uploads must not leave files, got %d", len(entries))
	}

	if _, _, err := s.save("../etc", "a.png", bytes.NewReader(img)); err == nil {
		t.Error("bad sub-directory should be refused")
	}

	if err := s.Remove(u1); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, strings.TrimPrefix(u1, Prefix))); !os.IsNotExist(err) {
		t.Error("Remove should delete the file")
	}
	if err := s.Remove("/uploads/../uploads.go"); err == nil {
		t.Error("Remove must refuse paths outside the store")
	}
}

func TestServe(t *testing.T) {
	s, _ := New(t.TempDir())
	u, _, err := s.save("hobbies", "a.png", bytes.NewReader(pngBytes(t, 2)))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(s.Dir, "secret.png"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(s.Dir, "hobbies", ".hidden.png"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(s.Dir, "hobbies", "note.txt"), []byte("x"), 0o644)

	get := func(p string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		req.URL.Path = p
		s.ServeHTTP(rec, req)
		return rec
	}
	rec := get(u)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("serve: %d %v", rec.Code, rec.Header())
	}
	for _, p := range []string{
		"/uploads/secret.png", "/uploads/hobbies/.hidden.png", "/uploads/hobbies/note.txt",
		"/uploads/hobbies/../secret.png", "/uploads/../uploads/hobbies/x.png", "/uploads/hobbies//a.png",
		"/uploads/hobbies/missing.png", "/uploads/hobbies",
	} {
		if rec := get(p); rec.Code != http.StatusNotFound {
			t.Errorf("%s: want 404, got %d", p, rec.Code)
		}
	}
}

func TestExportImport(t *testing.T) {
	src, _ := New(t.TempDir())
	u1, _, err := src.save("projects", "a.png", bytes.NewReader(pngBytes(t, 3)))
	if err != nil {
		t.Fatal(err)
	}
	u2, _, err := src.save("shelf", "b.png", bytes.NewReader(pngBytes(t, 4)))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(src.Dir, "stray.txt"), []byte("x"), 0o644)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if w, _ := zw.Create("other.db"); w != nil {
		w.Write([]byte("ignored: outside the prefix"))
	}
	if err := src.Export(zw, "uploads/"); err != nil {
		t.Fatal(err)
	}
	zw.Close()

	dst, _ := New(t.TempDir())
	if _, _, err := dst.save("projects", "a.png", bytes.NewReader(pngBytes(t, 3))); err != nil {
		t.Fatal(err)
	}
	st, err := dst.Import(readZip(t, buf.Bytes()), "uploads/")
	if err != nil || st != (ImportStats{Added: 1, Existing: 1}) {
		t.Fatalf("import = %+v, %v", st, err)
	}
	for _, u := range []string{u1, u2} {
		if _, err := os.Stat(filepath.Join(dst.Dir, strings.TrimPrefix(u, Prefix))); err != nil {
			t.Errorf("%s missing after import", u)
		}
	}

	// Hostile or wrong entries are skipped, never written.
	var evil bytes.Buffer
	zw = zip.NewWriter(&evil)
	for name, data := range map[string][]byte{
		"../escape.png":                 pngBytes(t, 5),
		"projects/.hidden.png":          pngBytes(t, 5),
		"projects/notimage.png":         []byte("hello"),
		"projects/0000000000000000.png": pngBytes(t, 5), // name doesn't match content
		"a/b/c.png":                     pngBytes(t, 5),
	} {
		w, _ := zw.Create(name)
		w.Write(data)
	}
	zw.Close()
	fresh, _ := New(filepath.Join(t.TempDir(), "up"))
	st, err = fresh.Import(readZip(t, evil.Bytes()), "")
	if err != nil || st != (ImportStats{Skipped: 5}) {
		t.Fatalf("evil import = %+v, %v", st, err)
	}
	var n int
	filepath.WalkDir(filepath.Dir(fresh.Dir), func(p string, d os.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			n++
		}
		return nil
	})
	if n != 0 {
		t.Errorf("evil import wrote %d files", n)
	}
}

func readZip(t *testing.T, b []byte) *zip.Reader {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return zr
}

func TestListAndHas(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := s.save("projects", "a.png", bytes.NewReader(pngBytes(t, 1)))
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := s.save("shelf", "b.png", bytes.NewReader(pngBytes(t, 2)))
	if err != nil {
		t.Fatal(err)
	}
	// Noise that must not be listed.
	for _, name := range []string{"projects/.upload-123", "projects/notes.txt", "Bad Dir/x.png"} {
		p := filepath.Join(s.Dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "projects" || got[1].Name != "shelf" ||
		len(got[0].URLs) != 1 || got[0].URLs[0] != a || len(got[1].URLs) != 1 || got[1].URLs[0] != b {
		t.Fatalf("List = %+v", got)
	}

	for url, want := range map[string]bool{
		a:                                true,
		b:                                true,
		"/uploads/projects/missing.png":  false,
		"/uploads/projects/notes.txt":    false,
		"/uploads/projects/.upload-123":  false,
		"/uploads/../" + a[len(Prefix):]: false,
		"/images/me.webp":                false,
		"":                               false,
	} {
		if s.Has(url) != want {
			t.Errorf("Has(%q) = %v, want %v", url, !want, want)
		}
	}
}
