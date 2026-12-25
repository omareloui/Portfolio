package admin

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/omareloui/portfolio/internal/db"
)

// A backup is one zip archive: the database at backupDB and every uploaded
// image under backupUploads.
const (
	backupDB      = "portfolio.db"
	backupUploads = "uploads/"
)

// maxImport caps an uploaded backup.
const maxImport = 1 << 30

// downloadBackup streams the database and every uploaded image as one zip.
func (a *Admin) downloadBackup(w http.ResponseWriter, r *http.Request) {
	dir, err := os.MkdirTemp("", "portfolio-export-")
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer os.RemoveAll(dir)

	// VACUUM INTO refuses to overwrite, so target a fresh path.
	path := filepath.Join(dir, backupDB)
	if err := a.cfg.DB.Snapshot(r.Context(), path); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	snap, err := os.Open(path)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer snap.Close()

	allowSlowUpload(w)
	name := "portfolio-" + time.Now().UTC().Format("20060102T150405Z") + ".zip"
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)

	// Headers are sent with the first byte, so a failure midway can only
	// cut the archive short; the client sees a corrupt zip.
	abort := func(err error) {
		slog.Error("backup export", "err", err)
		panic(http.ErrAbortHandler)
	}
	zw := zip.NewWriter(w)
	hdr := &zip.FileHeader{Name: backupDB, Method: zip.Deflate, Modified: time.Now().UTC()}
	hdr.SetMode(0o644)
	dst, err := zw.CreateHeader(hdr)
	if err != nil {
		abort(err)
	}
	if _, err := io.Copy(dst, snap); err != nil {
		abort(err)
	}
	if a.cfg.Uploads != nil {
		if err := a.cfg.Uploads.Export(zw, backupUploads); err != nil {
			abort(err)
		}
	}
	if err := zw.Close(); err != nil {
		abort(err)
	}
}

// importBackup restores a backup. It accepts the zip from downloadBackup and,
// for older backups, a bare database file or an images-only zip. The
// database (when present) is validated and restored first, then the images
// are added; images are never overwritten or deleted.
func (a *Admin) importBackup(w http.ResponseWriter, r *http.Request) {
	fail := func(msg string) { redirectFlash(w, r, "/admin/backup", "err", msg) }

	allowSlowUpload(w)
	r.Body = http.MaxBytesReader(w, r.Body, maxImport)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail("That file is too big (1 GB max).")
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
	file, fh, err := r.FormFile("file")
	if err != nil {
		fail("Pick a backup file to import.")
		return
	}
	defer file.Close()

	var (
		dbFile io.Reader // database to restore, if any
		zr     *zip.Reader
		prefix string // where the images live in zr
	)
	head := make([]byte, 16)
	n, _ := io.ReadFull(file, head)
	if bytes.Equal(head[:n], []byte("SQLite format 3\x00")) {
		dbFile = io.NewSectionReader(file, 0, fh.Size)
	} else {
		zr, err = zip.NewReader(file, fh.Size)
		if err != nil {
			fail("Not imported: not a backup .zip.")
			return
		}
		for _, f := range zr.File {
			if f.Name == backupDB && dbFile == nil {
				rc, err := f.Open()
				if err != nil {
					fail("Not imported: can't read " + backupDB + " in the archive.")
					return
				}
				defer rc.Close()
				dbFile = rc
			}
			if strings.HasPrefix(f.Name, backupUploads) {
				prefix = backupUploads
			}
		}
	}

	ctx := r.Context()
	var msgs []string
	if dbFile != nil {
		saved, err := a.restoreDB(ctx, dbFile)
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
		a.notify("database imported", "A database was imported from "+fh.Filename+" at /admin/backup.\n\n"+requestInfo(r))
		msg := "Database restored."
		if saved != "" {
			msg += " The previous one was saved as " + saved + "."
		}
		msgs = append(msgs, msg)
	}

	if zr != nil {
		msg, ok := a.importImages(zr, prefix, dbFile != nil)
		if !ok {
			if dbFile != nil {
				msg = strings.Join(msgs, " ") + " " + msg
			}
			fail(msg)
			return
		}
		if msg != "" {
			msgs = append(msgs, msg)
		}
	}
	redirectFlash(w, r, "/admin/backup", "ok", strings.Join(msgs, " "))
}

// restoreDB copies src to a temp file and restores the database from it.
func (a *Admin) restoreDB(ctx context.Context, src io.Reader) (saved string, err error) {
	tmp, err := os.CreateTemp("", "portfolio-import-*.db")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, src)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", fmt.Errorf("read database: %w", err)
	}
	return a.cfg.DB.Restore(ctx, tmp.Name(), "pre-import")
}

// importImages adds the images under prefix in zr. hasDB says the archive
// also held a database, so finding no images is fine.
func (a *Admin) importImages(zr *zip.Reader, prefix string, hasDB bool) (msg string, ok bool) {
	if a.cfg.Uploads == nil {
		if hasDB {
			return "", true
		}
		return "Uploads are not configured on this server.", false
	}
	st, err := a.cfg.Uploads.Import(zr, prefix)
	if err != nil {
		slog.Error("uploads import", "err", err, "stats", st)
		return fmt.Sprintf("Image import failed after adding %d images: %v.", st.Added, err), false
	}
	slog.Info("uploads imported", "added", st.Added, "existing", st.Existing, "skipped", st.Skipped)
	if st.Added+st.Existing == 0 && !hasDB {
		return fmt.Sprintf("Not imported: no database or images found in that archive (%d entries skipped).", st.Skipped), false
	}
	if st.Added+st.Existing+st.Skipped == 0 {
		return "", true
	}
	msg = fmt.Sprintf("Images: %d added, %d already there.", st.Added, st.Existing)
	if st.Skipped > 0 {
		msg += fmt.Sprintf(" %d entries skipped (not valid uploads).", st.Skipped)
	}
	return msg, true
}

// ---- copies kept on the server -------------------------------------------

// saveCopy snapshots the live database next to it, under the posted label.
func (a *Admin) saveCopy(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	label := "manual"
	if slug := slugLabel(r.PostForm.Get("label")); slug != "" {
		label += "-" + slug
	}
	path, err := a.cfg.DB.SaveCopy(r.Context(), label)
	if err != nil {
		redirectFlash(w, r, "/admin/backup", "err", "Snapshot failed: "+err.Error()+".")
		return
	}
	slog.Info("db snapshot saved", "path", path)
	redirectFlash(w, r, "/admin/backup", "ok", "Saved "+filepath.Base(path)+".")
}

// savedPath resolves the {name} of a kept copy, answering 404 when there's
// no such copy.
func (a *Admin) savedPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	p, ok := a.cfg.DB.SavedPath(r.PathValue("name"))
	if !ok {
		http.NotFound(w, r)
	}
	return p, ok
}

// confirmed reads a small form and checks its confirm=yes.
func confirmed(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	return r.ParseForm() == nil && r.PostForm.Get("confirm") == "yes"
}

// downloadSaved sends a kept copy as a .db file.
func (a *Admin) downloadSaved(w http.ResponseWriter, r *http.Request) {
	p, ok := a.savedPath(w, r)
	if !ok {
		return
	}
	allowSlowUpload(w)
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(p)+`"`)
	http.ServeFile(w, r, p)
}

// restoreSaved switches the live database to a kept copy. The current
// contents are kept as a copy first, so switching back is always possible.
func (a *Admin) restoreSaved(w http.ResponseWriter, r *http.Request) {
	p, ok := a.savedPath(w, r)
	if !ok {
		return
	}
	if !confirmed(w, r) {
		redirectFlash(w, r, "/admin/backup", "err", "Switch not confirmed.")
		return
	}
	ctx := r.Context()
	saved, err := a.cfg.DB.Restore(ctx, p, "pre-switch")
	if err != nil {
		if errors.Is(err, db.ErrInvalidImport) {
			redirectFlash(w, r, "/admin/backup", "err", "Not switched: "+err.Error()+".")
			return
		}
		slog.Error("db switch", "from", p, "err", err, "saved", saved)
		msg := "Switch failed: " + err.Error() + "."
		if saved != "" {
			msg += " The previous database was saved as " + filepath.Base(saved) + "."
		}
		redirectFlash(w, r, "/admin/backup", "err", msg)
		return
	}
	slog.Info("db switched", "from", p, "saved", saved)
	a.reload(ctx)
	a.notify("database switched", "The database was switched to the saved copy "+filepath.Base(p)+".\n\n"+requestInfo(r))
	redirectFlash(w, r, "/admin/backup", "ok", "Switched to "+filepath.Base(p)+". The previous database was saved as "+filepath.Base(saved)+".")
}

// removeSaved deletes a kept copy.
func (a *Admin) removeSaved(w http.ResponseWriter, r *http.Request) {
	p, ok := a.savedPath(w, r)
	if !ok {
		return
	}
	if !confirmed(w, r) {
		redirectFlash(w, r, "/admin/backup", "err", "Delete not confirmed.")
		return
	}
	if err := os.Remove(p); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	slog.Info("db copy deleted", "path", p)
	redirectFlash(w, r, "/admin/backup", "ok", "Deleted "+filepath.Base(p)+".")
}

// maxLabel caps a hand-typed copy label, as it ends up in a file name.
const maxLabel = 40

// slugLabel turns a typed label into lowercase words joined by dashes,
// safe in a file name ("Before redesign!" → "before-redesign").
func slugLabel(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if b.Len() >= maxLabel {
			break
		}
		if !('a' <= r && r <= 'z' || '0' <= r && r <= '9') {
			dash = true
			continue
		}
		if dash && b.Len() > 0 {
			b.WriteByte('-')
		}
		dash = false
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String()[:min(b.Len(), maxLabel)], "-")
}
