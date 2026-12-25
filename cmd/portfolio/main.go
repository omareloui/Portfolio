// Command portfolio serves omareloui.com.
//
//	portfolio          run the server (configured via environment, see below)
//	portfolio hashpw   read a password from stdin, print its argon2id hash
//
// Environment:
//
//	ADDR                 listen address            (default ":8080")
//	DB_PATH              SQLite file               (default "portfolio.db")
//	UPLOADS_DIR          admin image uploads       (default "uploads" next to DB_PATH)
//	ADMIN_PASSWORD_HASH  enables /admin            (from `portfolio hashpw`)
//	SESSION_KEY          secret for cookies/hashes (≥ 32 chars; random if unset)
//	TRUST_PROXY          "1" behind a reverse proxy (use X-Forwarded-For)
//	SECURE_COOKIES       "1" when served over HTTPS
//	LOG_LEVEL            debug | info | warn | error (default info)
//	MAIL_FROM            SES sender, e.g. "Omar Eloui <noreply@omareloui.com>";
//	                     unset logs mails instead (credentials: the AWS default
//	                     chain, the ECS task role in production; AWS_REGION)
//	GEOIP                "off" to skip the IP geolocation download (analytics
//	                     locations); otherwise kept in "geo" next to DB_PATH
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/omareloui/portfolio/internal/assets"
	"github.com/omareloui/portfolio/internal/auth"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/geo"
	"github.com/omareloui/portfolio/internal/mail"
	"github.com/omareloui/portfolio/internal/server"
	"github.com/omareloui/portfolio/internal/uploads"
)

// commit is set at build time (-ldflags "-X main.commit=<sha>") and served by /health.
var commit = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "hashpw" {
		if err := hashpw(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func hashpw() error {
	fmt.Fprint(os.Stderr, "Password (input is visible; pipe it in to avoid that): ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return err
	}
	pw := strings.TrimRight(line, "\r\n")
	if pw == "" {
		return errors.New("empty password")
	}
	if len(pw) < 12 {
		fmt.Fprintln(os.Stderr, "warning: short password; fine for local dev, use 12+ characters in production")
	}
	h, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	fmt.Println(h)
	return nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func truthy(key string) bool {
	switch strings.ToLower(os.Getenv(key)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func run() error {
	var level slog.Level
	_ = level.UnmarshalText([]byte(env("LOG_LEVEL", "info")))
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	key := []byte(os.Getenv("SESSION_KEY"))
	switch {
	case len(key) == 0:
		key = make([]byte, 32)
		rand.Read(key)
		slog.Warn("SESSION_KEY not set; using a random key (admin sessions reset on restart)")
	case len(key) < 32:
		return errors.New("SESSION_KEY must be at least 32 characters")
	default:
		sum := sha256.Sum256(key)
		key = sum[:]
	}

	dbPath := env("DB_PATH", "portfolio.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer database.Close()

	store, err := content.NewStore(ctx, database.RQ)
	if err != nil {
		return err
	}

	as, err := assets.New()
	if err != nil {
		return fmt.Errorf("assets: %w", err)
	}
	if as.Manifest["main.css"] == "" {
		return errors.New("no built assets embedded; run `go generate ./...` before building")
	}

	// Uploads live on the same volume as the database.
	up, err := uploads.New(env("UPLOADS_DIR", filepath.Join(filepath.Dir(dbPath), "uploads")))
	if err != nil {
		return fmt.Errorf("uploads dir: %w", err)
	}

	// Analytics locations: DB-IP's free city database, downloaded and
	// refreshed in the background next to the database.
	var geoDB *geo.DB
	if !strings.EqualFold(os.Getenv("GEOIP"), "off") {
		geoDB = geo.Open(filepath.Join(filepath.Dir(dbPath), "geo"))
		defer geoDB.Close()
	}

	var mailer mail.Sender = mail.Log{}
	if from := os.Getenv("MAIL_FROM"); from != "" {
		ses, err := mail.NewSES(ctx, from)
		if err != nil {
			return fmt.Errorf("mail: %w", err)
		}
		mailer = ses
	} else {
		slog.Info("MAIL_FROM not set; emails are logged, not sent")
	}

	cfg := server.Config{
		TrustProxy:        truthy("TRUST_PROXY"),
		SecureCookies:     truthy("SECURE_COOKIES"),
		AdminPasswordHash: os.Getenv("ADMIN_PASSWORD_HASH"),
		Commit:            commit,
		Uploads:           up,
		Geo:               geoDB,
		Mail:              mailer,
	}
	if cfg.AdminPasswordHash == "" {
		slog.Info("ADMIN_PASSWORD_HASH not set; /admin is disabled")
	}

	srv := server.New(cfg, database, store, as, auth.NewSessions(key, cfg.SecureCookies))
	if err := srv.Start(ctx); err != nil {
		return err
	}

	hs := &http.Server{
		Addr:              env("ADDR", ":8080"),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", hs.Addr, "commit", commit)
		errc <- hs.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := hs.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}
	return nil
}
