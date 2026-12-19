package admin

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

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
// adds their URLs to vals (column → value): appended to an Images list,
// replacing an Image. On error nothing new is left on disk; if the caller
// then fails to save, undo removes the files this request added.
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
	if r.MultipartForm == nil {
		return undo, nil
	}
	for _, f := range fields {
		if f.Kind != Images && f.Kind != Image {
			continue
		}
		files := r.MultipartForm.File[f.uploadName()]
		if len(files) == 0 {
			continue
		}
		if a.cfg.Uploads == nil {
			return undo, errNoUploads
		}
		if f.Kind == Image {
			files = files[:1]
		}
		var urls []string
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
		cur, _ := vals[f.Col].(string)
		if f.Kind == Images && cur != "" {
			urls = append([]string{cur}, urls...)
		}
		vals[f.Col] = strings.Join(urls, "\n")
	}
	return undo, nil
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
