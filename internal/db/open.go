package db

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/omareloui/portfolio/internal/i18n"
)

//go:embed schema.sql
var schemaSQL string

//go:embed migrations/002_media.sql
var migration002 string

//go:embed migrations/003_analytics.sql
var migration003 string

//go:embed migrations/004_hidden.sql
var migration004 string

//go:embed migrations/005_notify.sql
var migration005 string

//go:embed seed.sql
var seedSQL string

//go:embed quotes.json
var quotesJSON []byte

// pragmas keep SQLite's own memory small: a 2 MB page cache, no mmap.
var pragmas = []string{
	"journal_mode(WAL)",
	"synchronous(NORMAL)",
	"busy_timeout(5000)",
	"foreign_keys(ON)",
	"cache_size(-2000)",
	"mmap_size(0)",
	"temp_store(MEMORY)",
}

// DB bundles a single-connection writer with a small reader pool.
// SQLite allows one writer at a time anyway; a dedicated writer avoids
// SQLITE_BUSY churn, and WAL lets readers proceed concurrently.
type DB struct {
	// Path is the database file on disk.
	Path string
	W    *sql.DB
	R    *sql.DB
	WQ   *Queries
	RQ   *Queries
}

func dsn(path string, readOnly bool) string {
	q := url.Values{}
	for _, p := range pragmas {
		// journal_mode is persistent and set by the writer; a read-only
		// connection can't change it.
		if readOnly && strings.HasPrefix(p, "journal_mode") {
			continue
		}
		q.Add("_pragma", p)
	}
	if readOnly {
		q.Add("mode", "ro")
	} else {
		q.Add("_txlock", "immediate")
	}
	return "file:" + path + "?" + q.Encode()
}

// Open opens (creating if needed) the database at path, migrates it and
// seeds it when brand new.
func Open(ctx context.Context, path string) (*DB, error) {
	w, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, err
	}
	w.SetMaxOpenConns(1)
	w.SetMaxIdleConns(1)
	w.SetConnMaxLifetime(0)

	if err := migrate(ctx, w); err != nil {
		w.Close()
		return nil, err
	}

	r, err := sql.Open("sqlite", dsn(path, true))
	if err != nil {
		w.Close()
		return nil, err
	}
	r.SetMaxOpenConns(2)
	r.SetMaxIdleConns(1)

	return &DB{Path: path, W: w, R: r, WQ: New(w), RQ: New(r)}, nil
}

func (d *DB) Close() error {
	_, _ = d.W.Exec("PRAGMA optimize")
	rerr := d.R.Close()
	if err := d.W.Close(); err != nil {
		return err
	}
	return rerr
}

// migrations[i] upgrades user_version i → i+1. Append only.
var migrations = []string{
	schemaSQL,
	migration002,
	migration003,
	migration004,
	migration005,
}

func migrate(ctx context.Context, w *sql.DB) error {
	var version int
	if err := w.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}
	fresh := version == 0

	for i := version; i < len(migrations); i++ {
		tx, err := w.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}

	if fresh {
		if err := seed(ctx, w); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	if err := syncUIText(ctx, w); err != nil {
		return fmt.Errorf("ui text: %w", err)
	}
	return nil
}

// syncUIText adds any site-copy key the code knows about but the database
// doesn't have yet, with its built-in defaults. Existing rows (and admin
// edits) are left alone.
func syncUIText(ctx context.Context, w *sql.DB) error {
	tx, err := w.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := New(tx)
	for _, k := range i18n.Keys() {
		t := i18n.Defaults[k]
		if err := q.EnsureUIText(ctx, EnsureUITextParams{Key: k, Value: t.EN, ValueEs: t.ES, ValueAr: t.AR}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func seed(ctx context.Context, w *sql.DB) error {
	tx, err := w.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, seedSQL); err != nil {
		return err
	}

	var payload struct {
		Quotes []struct {
			Text   string  `json:"text"`
			Author *string `json:"author"`
		} `json:"quotes"`
	}
	if err := json.Unmarshal(quotesJSON, &payload); err != nil {
		return fmt.Errorf("quotes.json: %w", err)
	}
	q := New(tx)
	for _, it := range payload.Quotes {
		author := ""
		if it.Author != nil {
			author = strings.TrimSpace(*it.Author)
		}
		if err := q.InsertQuote(ctx, InsertQuoteParams{Text: strings.TrimSpace(it.Text), Author: author}); err != nil {
			return err
		}
	}
	return tx.Commit()
}
