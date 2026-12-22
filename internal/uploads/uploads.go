// Package uploads stores images uploaded from the admin on disk (the data
// volume, next to the database) and serves them under /uploads/.
//
// Files are named by a hash of their content, so the same image uploaded
// twice is stored once and every URL can be cached forever. Only raster
// images are accepted, and their type is sniffed from the bytes, never taken
// from the client's filename or headers.
package uploads

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// MaxFile caps a single uploaded image.
const MaxFile = 10 << 20

// Prefix is the URL path every upload is served under.
const Prefix = "/uploads/"

// ErrInvalid wraps every reason an upload is rejected (as opposed to a disk
// failure).
var ErrInvalid = errors.New("invalid upload")

// types maps each accepted extension to its Content-Type.
var types = map[string]string{
	".jpg":  "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
}

// subRe is a trusted sub-directory name (a resource slug).
var subRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

type Store struct {
	// Dir is the root directory uploads are written to.
	Dir string
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

// Save validates fh as an image and stores it under sub, returning its URL.
// created is false when the same image was already stored.
func (s *Store) Save(sub string, fh *multipart.FileHeader) (url string, created bool, err error) {
	if fh.Size > MaxFile {
		return "", false, fmt.Errorf("%w: %s is too big (10 MB max)", ErrInvalid, fh.Filename)
	}
	f, err := fh.Open()
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	return s.save(sub, fh.Filename, f)
}

// Remove deletes the upload at url (as returned by Save). Only call it for
// a file this request created: an older one may be used elsewhere.
func (s *Store) Remove(url string) error {
	rel, ok := strings.CutPrefix(url, Prefix)
	if !ok || !validRel(rel) {
		return fmt.Errorf("uploads: not an upload: %q", url)
	}
	return os.Remove(filepath.Join(s.Dir, filepath.FromSlash(rel)))
}

// Folder is one sub-directory of stored images.
type Folder struct {
	Name string
	URLs []string // newest first
}

// List returns every stored image, grouped by sub-directory (sorted by
// name). Temp files, hidden files and anything that isn't a served image
// type are skipped.
func (s *Store) List() ([]Folder, error) {
	dirs, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	var out []Folder
	for _, d := range dirs {
		if !d.IsDir() || !subRe.MatchString(d.Name()) {
			continue
		}
		ents, err := os.ReadDir(filepath.Join(s.Dir, d.Name()))
		if err != nil {
			return nil, err
		}
		type file struct {
			url string
			mod time.Time
		}
		var files []file
		for _, e := range ents {
			rel := d.Name() + "/" + e.Name()
			if !e.Type().IsRegular() || types[path.Ext(rel)] == "" || !validRel(rel) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue // removed meanwhile
			}
			files = append(files, file{Prefix + rel, info.ModTime()})
		}
		if len(files) == 0 {
			continue
		}
		slices.SortStableFunc(files, func(a, b file) int { return b.mod.Compare(a.mod) })
		f := Folder{Name: d.Name()}
		for _, x := range files {
			f.URLs = append(f.URLs, x.url)
		}
		out = append(out, f)
	}
	return out, nil
}

// Has reports whether url names a stored image.
func (s *Store) Has(url string) bool {
	rel, ok := strings.CutPrefix(url, Prefix)
	if !ok || types[path.Ext(rel)] == "" || !validRel(rel) {
		return false
	}
	fi, err := os.Stat(filepath.Join(s.Dir, filepath.FromSlash(rel)))
	return err == nil && fi.Mode().IsRegular()
}

func (s *Store) save(sub, name string, r io.Reader) (url string, created bool, err error) {
	if !subRe.MatchString(sub) {
		return "", false, fmt.Errorf("uploads: bad sub-directory %q", sub)
	}
	dir := filepath.Join(s.Dir, sub)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", false, err
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return "", false, err
	}
	defer os.Remove(tmp.Name()) // no-op after the rename

	h := sha256.New()
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		tmp.Close()
		return "", false, err
	}
	head = head[:n]
	ext := sniff(head)
	if ext == "" {
		tmp.Close()
		return "", false, fmt.Errorf("%w: %s is not a JPEG, PNG, GIF, WebP or AVIF image", ErrInvalid, name)
	}
	written, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(io.MultiReader(bytes.NewReader(head), r), MaxFile+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", false, err
	}
	if written > MaxFile {
		return "", false, fmt.Errorf("%w: %s is too big (10 MB max)", ErrInvalid, name)
	}

	file := hex.EncodeToString(h.Sum(nil))[:16] + ext
	dst := filepath.Join(dir, file)
	url = Prefix + sub + "/" + file
	if _, err := os.Stat(dst); err == nil {
		return url, false, nil // already stored
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", false, err
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return "", false, err
	}
	return url, true, nil
}

// sniff returns the extension for an accepted image, or "".
func sniff(head []byte) string {
	// AVIF: an ISO BMFF "ftyp" box with an avif/avis brand.
	if len(head) >= 12 && string(head[4:8]) == "ftyp" {
		if b := string(head[8:12]); b == "avif" || b == "avis" {
			return ".avif"
		}
	}
	switch http.DetectContentType(head) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	}
	return ""
}

// ServeHTTP serves GET /uploads/<sub>/<file>.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rel, ok := strings.CutPrefix(r.URL.Path, Prefix)
	ctype := types[path.Ext(rel)]
	if !ok || ctype == "" || !validRel(rel) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(s.Dir, filepath.FromSlash(rel)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, "", fi.ModTime(), f)
}

// validRel accepts exactly "<sub>/<name>.<ext>" with no dot-segments or
// hidden files.
func validRel(rel string) bool {
	sub, file, ok := strings.Cut(rel, "/")
	if !ok || !subRe.MatchString(sub) || file == "" || strings.Contains(file, "/") || strings.HasPrefix(file, ".") {
		return false
	}
	return path.Clean(rel) == rel
}
