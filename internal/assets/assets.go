// Package assets serves the front-end built by tools/assets, embedded into
// the binary. Embedded data lives in the executable's read-only segment
// (mapped by the OS, not the Go heap), and every text asset is served from
// its precompressed .br/.gz sibling, so serving static files costs no
// compression CPU and almost no allocation.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:generate go run ../../tools/assets

//go:embed all:dist
var embedded embed.FS

// FS is the dist directory (manifest.json, _assets/, images/, …).
var FS, _ = fs.Sub(embedded, "dist")

type entry struct {
	etag  string
	ctype string
	cache string
	br    bool
	gz    bool
}

type Server struct {
	files    map[string]entry
	Manifest map[string]string
}

func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
	_ = mime.AddExtensionType(".webp", "image/webp")
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

// New indexes the embedded files once (content hash → ETag).
func New() (*Server, error) {
	s := &Server{files: map[string]entry{}, Manifest: map[string]string{}}

	if b, err := fs.ReadFile(FS, "manifest.json"); err == nil {
		if err := json.Unmarshal(b, &s.Manifest); err != nil {
			return nil, err
		}
	}

	err := fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if p == "manifest.json" || strings.HasSuffix(p, ".br") || strings.HasSuffix(p, ".gz") || strings.HasPrefix(path.Base(p), ".") {
			return nil
		}
		f, err := FS.Open(p)
		if err != nil {
			return err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return err
		}
		e := entry{
			etag:  `"` + base64.RawURLEncoding.EncodeToString(h.Sum(nil)[:12]) + `"`,
			ctype: mime.TypeByExtension(path.Ext(p)),
			cache: cacheControl(p),
		}
		if e.ctype == "" {
			e.ctype = "application/octet-stream"
		}
		_, e.br = statOK(p + ".br")
		_, e.gz = statOK(p + ".gz")
		s.files["/"+p] = e
		return nil
	})
	return s, err
}

func statOK(p string) (fs.FileInfo, bool) {
	fi, err := fs.Stat(FS, p)
	return fi, err == nil
}

func cacheControl(p string) string {
	switch {
	case strings.HasPrefix(p, "_assets/"):
		return "public, max-age=31536000, immutable"
	case p == "sw.js":
		return "no-cache"
	case strings.HasSuffix(p, ".webmanifest"):
		return "public, max-age=86400"
	default: // images, fonts, icons
		return "public, max-age=2592000"
	}
}

// Has reports whether urlPath is an embedded file.
func (s *Server) Has(urlPath string) bool {
	_, ok := s.files[urlPath]
	return ok
}

// Serve writes the file at urlPath. The caller must check Has first.
func (s *Server) Serve(w http.ResponseWriter, r *http.Request, urlPath string) {
	e := s.files[urlPath]
	h := w.Header()
	h.Set("Content-Type", e.ctype)
	h.Set("Cache-Control", e.cache)
	etag := e.etag

	name := strings.TrimPrefix(urlPath, "/")
	if e.br || e.gz {
		h.Add("Vary", "Accept-Encoding")
		switch enc := PickEncoding(r.Header.Get("Accept-Encoding")); {
		case enc == "br" && e.br:
			name += ".br"
			h.Set("Content-Encoding", "br")
			etag = etag[:len(etag)-1] + `-br"`
		case enc != "" && e.gz:
			name += ".gz"
			h.Set("Content-Encoding", "gzip")
			etag = etag[:len(etag)-1] + `-gz"`
		}
	}
	// Each encoded representation gets its own strong ETag.
	h.Set("ETag", etag)

	f, err := FS.Open(name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "unseekable", http.StatusInternalServerError)
		return
	}
	// ServeContent handles If-None-Match / Range / HEAD for us.
	http.ServeContent(w, r, "", zeroTime, rs)
}

// PickEncoding returns "br", "gzip" or "" from an Accept-Encoding header.
// q-values are honored only for q=0 (explicit refusal), which is all
// browsers ever send in practice.
func PickEncoding(accept string) string {
	var br, gz bool
	for _, part := range strings.Split(accept, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.Contains(strings.ReplaceAll(params, " ", ""), "q=0") && !strings.Contains(params, "q=0.") {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "br":
			br = true
		case "gzip":
			gz = true
		}
	}
	switch {
	case br:
		return "br"
	case gz:
		return "gzip"
	}
	return ""
}
