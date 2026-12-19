package db

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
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
// first; on success the previous contents are kept next to the live file and
// its path is returned (empty when the database has no path on disk).
func (d *DB) Restore(ctx context.Context, src string) (saved string, err error) {
	if err := d.validate(ctx, src); err != nil {
		return "", err
	}

	if d.Path != "" {
		saved = d.Path + ".pre-import-" + time.Now().UTC().Format("20060102T150405Z") + ".db"
		if err := d.Snapshot(ctx, saved); err != nil {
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
