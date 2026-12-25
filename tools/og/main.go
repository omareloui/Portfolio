// Command og renders the social preview image (og:image / twitter:image)
// from view.OGCard, the home hero drawn with the site's built stylesheet, so
// the image keeps up with the brand:
//
//	web/public/images/heading.png   1200×630
//
// It serves the card and the embedded front-end on a local port and
// screenshots it with a headless Chromium-based browser (Edge, Chromium or
// Chrome; set OG_BROWSER to pick one). Build the front-end first.
//
// Run from the repo root: `go run ./tools/og` (or `make og`).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/omareloui/portfolio/internal/assets"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/view"
)

func main() {
	out := flag.String("o", "web/public/images/heading.png", "output PNG")
	city := flag.String("city", "Cairo", "city under the photo")
	country := flag.String("country", "Egypt", "country under the photo")
	flag.Parse()
	if err := run(*out, *city, *country); err != nil {
		log.Fatal(err)
	}
}

func run(out, city, country string) error {
	browser, err := findBrowser()
	if err != nil {
		return err
	}
	static, err := assets.New()
	if err != nil {
		return err
	}
	css := static.Manifest["main.css"]
	if css == "" {
		return errors.New("no main.css in the asset manifest: run `make assets` first")
	}

	// Built-in copy only (no DB): the image shows the default text.
	snap := &content.Snapshot{Lang: i18n.EN}
	snap.Settings.City, snap.Settings.Country = city, country

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !static.Has(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		static.Serve(w, r, r.URL.Path)
	})
	mux.HandleFunc("GET /og", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := view.OGCard(css, snap).Render(r.Context(), w); err != nil {
			log.Print(err)
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(ln)
	defer srv.Close()

	profile, err := os.MkdirTemp("", "og-browser-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	size := strconv.Itoa(view.OGCardW) + "," + strconv.Itoa(view.OGCardH)
	cmd := exec.CommandContext(ctx, browser,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--hide-scrollbars",
		"--force-device-scale-factor=1",
		"--force-prefers-reduced-motion", // draw the scribble, skip intros
		"--virtual-time-budget=5000",     // wait for fonts and the photo
		"--user-data-dir="+profile,
		"--window-size="+size,
		"--screenshot="+out,
		"http://"+ln.Addr().String()+"/og",
	)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", browser, err, b)
	}
	return check(out)
}

// check makes sure the screenshot came out at the card's size.
func check(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return err
	}
	if cfg.Width != view.OGCardW || cfg.Height != view.OGCardH {
		return fmt.Errorf("%s is %dx%d, want %dx%d", name, cfg.Width, cfg.Height, view.OGCardW, view.OGCardH)
	}
	fmt.Printf("wrote %s (%dx%d)\n", name, cfg.Width, cfg.Height)
	return nil
}

func findBrowser() (string, error) {
	if b := os.Getenv("OG_BROWSER"); b != "" {
		return b, nil
	}
	for _, b := range []string{"microsoft-edge", "microsoft-edge-stable", "chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if p, err := exec.LookPath(b); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chromium-based browser found; set OG_BROWSER")
}
