package admin

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/omareloui/portfolio/internal/db"
)

// maxImport caps an uploaded database.
const maxImport = 64 << 20

// downloadDB streams a consistent snapshot of the whole database.
func (a *Admin) downloadDB(w http.ResponseWriter, r *http.Request) {
	dir, err := os.MkdirTemp("", "portfolio-export-")
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer os.RemoveAll(dir)

	// VACUUM INTO refuses to overwrite, so target a fresh path.
	path := filepath.Join(dir, "export.db")
	if err := a.cfg.DB.Snapshot(r.Context(), path); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer f.Close()

	name := "portfolio-" + time.Now().UTC().Format("20060102T150405Z") + ".db"
	h := w.Header()
	h.Set("Content-Type", "application/vnd.sqlite3")
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeContent(w, r, name, time.Time{}, f)
}

// importDB replaces the database with an uploaded one.
func (a *Admin) importDB(w http.ResponseWriter, r *http.Request) {
	fail := func(msg string) { redirectFlash(w, r, "/admin", "err", msg) }

	allowSlowUpload(w)
	r.Body = http.MaxBytesReader(w, r.Body, maxImport)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail("That file is too big (64 MB max).")
			return
		}
		fail("Upload failed: " + err.Error())
		return
	}
	defer r.MultipartForm.RemoveAll()

	if r.PostForm.Get("confirm") != "yes" {
		fail("Import not confirmed.")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		fail("Pick a database file to import.")
		return
	}
	defer file.Close()

	tmp, err := os.CreateTemp("", "portfolio-import-*.db")
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, file)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}

	ctx := r.Context()
	saved, err := a.cfg.DB.Restore(ctx, tmp.Name())
	if err != nil {
		if errors.Is(err, db.ErrInvalidImport) {
			fail("Not imported: " + err.Error() + ".")
			return
		}
		slog.Error("db import", "err", err, "saved", saved)
		msg := "Import failed: " + err.Error() + "."
		if saved != "" {
			msg += " The previous database was saved as " + saved + "."
		}
		fail(msg)
		return
	}
	slog.Info("db imported", "saved", saved)
	a.reload(ctx)

	msg := "Imported."
	if saved != "" {
		msg += " The previous database was saved as " + saved + "."
	}
	redirectFlash(w, r, "/admin", "ok", msg)
}
