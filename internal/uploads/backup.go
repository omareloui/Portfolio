package uploads

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ImportStats reports what Import did with each archive entry.
type ImportStats struct {
	Added, Existing, Skipped int
}

// Export adds every stored upload to zw as "<prefix><sub>/<file>"
// entries. Images are already compressed, so entries are stored as-is. The
// caller closes zw.
func (s *Store) Export(zw *zip.Writer, prefix string) error {
	subs, err := os.ReadDir(s.Dir)
	if err != nil {
		return err
	}
	for _, sub := range subs {
		if !sub.IsDir() || !subRe.MatchString(sub.Name()) {
			continue
		}
		files, err := os.ReadDir(filepath.Join(s.Dir, sub.Name()))
		if err != nil {
			return err
		}
		for _, f := range files {
			rel := sub.Name() + "/" + f.Name()
			if !f.Type().IsRegular() || !validRel(rel) || types[path.Ext(rel)] == "" {
				continue
			}
			if err := s.exportFile(zw, prefix, rel); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) exportFile(zw *zip.Writer, prefix, rel string) error {
	f, err := os.Open(filepath.Join(s.Dir, filepath.FromSlash(rel)))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // removed meanwhile
		}
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	hdr := &zip.FileHeader{Name: prefix + rel, Method: zip.Store, Modified: fi.ModTime().UTC()}
	hdr.SetMode(0o644)
	dst, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, f)
	return err
}

// Import adds every image under prefix in zr (as written by Export) to the
// store; entries outside prefix are ignored. It never overwrites or deletes:
// files are named by their content, so an existing name already holds the
// same image. Entries that aren't valid "<sub>/<file>" images are skipped,
// each checked exactly like an admin upload.
func (s *Store) Import(zr *zip.Reader, prefix string) (ImportStats, error) {
	var st ImportStats
	// Stable order makes the result reproducible.
	files := slices.Clone(zr.File)
	slices.SortFunc(files, func(a, b *zip.File) int { return strings.Compare(a.Name, b.Name) })
	for _, f := range files {
		if f.FileInfo().IsDir() {
			continue
		}
		rel, ok := strings.CutPrefix(f.Name, prefix)
		if !ok {
			continue
		}
		if !validRel(rel) || types[path.Ext(rel)] == "" || f.UncompressedSize64 > MaxFile {
			st.Skipped++
			continue
		}
		created, err := s.importFile(f, rel)
		switch {
		case errors.Is(err, ErrInvalid):
			st.Skipped++
		case err != nil:
			return st, err
		case created:
			st.Added++
		default:
			st.Existing++
		}
	}
	return st, nil
}

func (s *Store) importFile(f *zip.File, rel string) (created bool, err error) {
	rc, err := f.Open()
	if err != nil {
		return false, ErrInvalid
	}
	defer rc.Close()
	sub, name := path.Split(rel)
	url, created, err := s.save(sub[:len(sub)-1], name, rc)
	if err != nil {
		// A corrupt entry (bad checksum, truncated data) is the archive's
		// fault, not the disk's.
		if errors.Is(err, zip.ErrChecksum) || errors.Is(err, zip.ErrFormat) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, ErrInvalid
		}
		return false, err
	}
	if url != Prefix+rel {
		// The content doesn't match its name, so nothing references it.
		if created {
			_ = s.Remove(url)
		}
		return false, ErrInvalid
	}
	if created && !f.Modified.IsZero() {
		p := filepath.Join(s.Dir, filepath.FromSlash(rel))
		_ = os.Chtimes(p, time.Now(), f.Modified)
	}
	return created, nil
}
