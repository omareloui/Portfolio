package admin

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/uploads"
)

// maxUploadForm caps a whole multipart edit form (fields plus images).
const maxUploadForm = 64 << 20

// errNoUploads is returned when files are posted but no upload store is set.
var errNoUploads = errors.New("uploads are not configured on this server")

// allowSlowUpload gives a large upload more time than the server's global
// read/write timeouts.
func allowSlowUpload(w http.ResponseWriter) {
	rc := http.NewResponseController(w)
	deadline := time.Now().Add(3 * time.Minute)
	_ = rc.SetReadDeadline(deadline)
	_ = rc.SetWriteDeadline(deadline)
}

// readForm parses a url-encoded form capped at limit, or a multipart one
// (with uploads) capped at maxUploadForm. msg is a problem to show the
// user; err means the request is malformed. When r.MultipartForm is set the
// caller removes its temp files.
func readForm(w http.ResponseWriter, r *http.Request, limit int64) (msg string, err error) {
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct != "multipart/form-data" {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		return "", r.ParseForm()
	}
	allowSlowUpload(w)
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadForm)
	// Small in-memory budget: files spill to temp files, keeping the heap small.
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
			return "That's too much to upload at once (64 MB max). Try fewer files.", nil
		}
		return "", err
	}
	return "", nil
}

// attachUploads stores the files posted for each Images / Image field and
// adds their URLs, plus any images picked from the library, to vals
// (column → value): appended to an Images list (without duplicates),
// replacing an Image (an upload wins over a pick). On error nothing new is
// left on disk; if the caller then fails to save, undo removes the files
// this request added. Picked images are never removed.
func (a *Admin) attachUploads(fields []Field, r *http.Request, vals map[string]any) (undo func(), err error) {
	var created []string
	undo = func() {
		for _, u := range created {
			if err := a.cfg.Uploads.Remove(u); err != nil {
				slog.Warn("remove unused upload", "url", u, "err", err)
			}
		}
		created = nil
	}
	defer func() {
		if err != nil {
			undo()
		}
	}()
	for _, f := range fields {
		if f.Kind != Images && f.Kind != Image {
			continue
		}
		urls := a.picked(f, r)
		var files []*multipart.FileHeader
		if r.MultipartForm != nil {
			files = r.MultipartForm.File[f.uploadName()]
		}
		if len(urls) == 0 && len(files) == 0 {
			continue
		}
		if a.cfg.Uploads == nil {
			return undo, errNoUploads
		}
		if f.Kind == Image && len(files) > 1 {
			files = files[:1]
		}
		for _, fh := range files {
			u, isNew, err := a.cfg.Uploads.Save(f.Upload, fh)
			if err != nil {
				return undo, err
			}
			if isNew {
				created = append(created, u)
			}
			urls = append(urls, u)
		}
		if f.Kind == Image {
			vals[f.Col] = urls[len(urls)-1]
			continue
		}
		cur, _ := vals[f.Col].(string)
		all := content.Lines(cur)
		for _, u := range urls {
			if !slices.Contains(all, u) {
				all = append(all, u)
			}
		}
		vals[f.Col] = strings.Join(all, "\n")
	}
	return undo, nil
}

// picked returns the stored images picked from f's library, ignoring any
// value that isn't one.
func (a *Admin) picked(f Field, r *http.Request) []string {
	if a.cfg.Uploads == nil {
		return nil
	}
	var urls []string
	for _, u := range r.PostForm[f.pickName()] {
		if a.cfg.Uploads.Has(u) {
			urls = append(urls, u)
		}
	}
	return urls
}

// libraryKey carries the stored images into the form templates.
type libraryKey struct{}

// withLibrary returns r's context, carrying the stored images when fields
// has an image field to pick them for.
func (a *Admin) withLibrary(r *http.Request, fields []Field) context.Context {
	ctx := r.Context()
	if a.cfg.Uploads == nil || !slices.ContainsFunc(fields, func(f Field) bool { return f.Kind == Images || f.Kind == Image }) {
		return ctx
	}
	lib, err := a.cfg.Uploads.List()
	if err != nil {
		slog.Warn("list uploads", "err", err)
		return ctx
	}
	return context.WithValue(ctx, libraryKey{}, lib)
}

func libraryFrom(ctx context.Context) []uploads.Folder {
	lib, _ := ctx.Value(libraryKey{}).([]uploads.Folder)
	return lib
}

// uploadErr turns a rejected upload into a message for the user.
func uploadErr(err error) (string, bool) {
	switch {
	case errors.Is(err, uploads.ErrInvalid):
		return "Upload rejected: " + strings.TrimPrefix(err.Error(), uploads.ErrInvalid.Error()+": ") + ".", true
	case errors.Is(err, errNoUploads):
		return "Upload failed: " + err.Error() + ".", true
	}
	return "", false
}
