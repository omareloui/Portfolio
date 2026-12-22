package db

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"modernc.org/sqlite"
)

// sqliteMagic is the first 16 bytes of every SQLite 3 database file.
var sqliteMagic = []byte("SQLite format 3\x00")

// requiredTables must all exist in an imported database.
var requiredTables = []string{
	"settings", "ui_text", "socials", "now_lines", "work", "projects", "tech_groups",
	"greetings", "hobbies", "languages", "setup", "routine", "plans",
	"counters", "quotes", "guestbook", "hearts",
}

// ErrInvalidImport wraps every reason an uploaded database is rejected
// before the live one is touched.
var ErrInvalidImport = errors.New("invalid database")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidImport, fmt.Sprintf(format, args...))
}

// Snapshot writes a consistent, compacted copy of the live database to dst,
// which must not exist yet.
func (d *DB) Snapshot(ctx context.Context, dst string) error {
	_, err := d.W.ExecContext(ctx, "VACUUM INTO ?", dst)
	return err
}

// Restore replaces the live database's contents with the database file at
// src, in place, so every open handle sees the new data. src is validated
// first; on success the previous contents are kept next to the live file
// (see SaveCopy, with label) and its path is returned (empty when the
// database has no path on disk).
func (d *DB) Restore(ctx context.Context, src, label string) (saved string, err error) {
	if err := d.validate(ctx, src); err != nil {
		return "", err
	}

	if d.Path != "" {
		if saved, err = d.SaveCopy(ctx, label); err != nil {
			return "", fmt.Errorf("save current database: %w", err)
		}
	}

	conn, err := d.W.Conn(ctx)
	if err != nil {
		return saved, err
	}
	defer conn.Close()
	err = conn.Raw(func(dc any) error {
		r, ok := dc.(interface {
			NewRestore(string) (*sqlite.Backup, error)
		})
		if !ok {
			return errors.New("sqlite driver does not support restore")
		}
		b, err := r.NewRestore(roURI(src))
		if err != nil {
			return err
		}
		for more := true; more; {
			if more, err = b.Step(-1); err != nil {
				b.Finish()
				return err
			}
		}
		return b.Finish()
	})
	if err != nil {
		return saved, fmt.Errorf("restore: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return saved, err
	}
	conn.Close()

	// An older export may predate later migrations.
	if err := migrate(ctx, d.W); err != nil {
		return saved, err
	}
	return saved, nil
}

func roURI(path string) string {
	return "file:" + path + "?mode=ro"
}

// validate checks that src is a healthy database this app can use.
func (d *DB) validate(ctx context.Context, src string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	head := make([]byte, len(sqliteMagic))
	_, err = io.ReadFull(f, head)
	f.Close()
	if err != nil || !bytes.Equal(head, sqliteMagic) {
		return invalid("not an SQLite database")
	}

	sdb, err := sql.Open("sqlite", roURI(src))
	if err != nil {
		return err
	}
	defer sdb.Close()

	var check string
	if err := sdb.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check); err != nil {
		return invalid("can't read it: %v", err)
	}
	if check != "ok" {
		return invalid("integrity check failed: %s", check)
	}

	var version int
	if err := sdb.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return invalid("can't read its version: %v", err)
	}
	if version < 1 || version > len(migrations) {
		return invalid("schema version %d; this app supports 1 to %d", version, len(migrations))
	}

	for _, t := range requiredTables {
		var n int
		if err := sdb.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", t).Scan(&n); err != nil {
			return invalid("can't read its schema: %v", err)
		}
		if n == 0 {
			return invalid("missing table %q", t)
		}
	}

	// A WAL database can't change its page size during a restore.
	var srcPage, livePage int
	if err := sdb.QueryRowContext(ctx, "PRAGMA page_size").Scan(&srcPage); err != nil {
		return invalid("can't read its page size: %v", err)
	}
	if err := d.W.QueryRowContext(ctx, "PRAGMA page_size").Scan(&livePage); err != nil {
		return err
	}
	if srcPage != livePage {
		return invalid("page size %d differs from the live database's %d; run `VACUUM` with `PRAGMA page_size = %d` on it first", srcPage, livePage, livePage)
	}
	return nil
}

// savedTimeLayout stamps the copies SaveCopy keeps.
const savedTimeLayout = "20060102T150405Z"

// labelRe is a valid SaveCopy label.
var labelRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Saved is a copy of the database kept next to the live file, named
// "<db file>.<label>-<time>.db".
type Saved struct {
	Name  string // file name, relative to the live database's directory
	Label string // why it was made, e.g. "pre-import"
	Time  time.Time
	Size  int64
}

// SaveCopy snapshots the live database next to it as
// "<db file>.<label>-<time>.db" and returns the copy's path.
func (d *DB) SaveCopy(ctx context.Context, label string) (string, error) {
	if d.Path == "" {
		return "", errors.New("the database has no file on disk")
	}
	if !labelRe.MatchString(label) {
		return "", fmt.Errorf("bad label %q", label)
	}
	stamp := time.Now().UTC().Format(savedTimeLayout)
	path := d.Path + "." + label + "-" + stamp + ".db"
	// VACUUM INTO won't overwrite, so a second copy in the same second gets
	// a suffix.
	for i := 2; ; i++ {
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			break
		}
		path = fmt.Sprintf("%s.%s-%s-%d.db", d.Path, label, stamp, i)
	}
	return path, d.Snapshot(ctx, path)
}

// savedRe splits a saved copy's name (after the live file's name and a dot)
// into its label and time.
var savedRe = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_-]*?)(?:-(\d{8}T\d{6}Z)(?:-\d+)?)?\.db$`)

// ListSaved lists the copies kept next to the live database, newest first.
func (d *DB) ListSaved() ([]Saved, error) {
	if d.Path == "" {
		return nil, nil
	}
	dir, base := filepath.Split(d.Path)
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Saved
	for _, e := range entries {
		s, ok := parseSaved(base, e.Name())
		if !ok || !e.Type().IsRegular() {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue // removed meanwhile
		}
		s.Size = fi.Size()
		if s.Time.IsZero() {
			s.Time = fi.ModTime().UTC()
		}
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b Saved) int {
		if c := b.Time.Compare(a.Time); c != 0 {
			return c
		}
		return strings.Compare(b.Name, a.Name)
	})
	return out, nil
}

func parseSaved(base, name string) (Saved, bool) {
	rest, ok := strings.CutPrefix(name, base+".")
	if !ok {
		return Saved{}, false
	}
	m := savedRe.FindStringSubmatch(rest)
	if m == nil {
		return Saved{}, false
	}
	s := Saved{Name: name, Label: m[1]}
	if m[2] != "" {
		s.Time, _ = time.Parse(savedTimeLayout, m[2])
	}
	return s, true
}

// SavedPath returns the path of the saved copy called name, or false when
// name isn't one (so it can't point anywhere else).
func (d *DB) SavedPath(name string) (string, bool) {
	if d.Path == "" || name != filepath.Base(name) {
		return "", false
	}
	if _, ok := parseSaved(filepath.Base(d.Path), name); !ok {
		return "", false
	}
	p := filepath.Join(filepath.Dir(d.Path), name)
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return "", false
	}
	return p, true
}
