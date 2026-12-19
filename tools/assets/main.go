// Command assets builds the static front-end into internal/assets/dist:
//
//   - bundles + minifies web/css/main.css, web/ts/main.ts and the admin-only
//     web/ts/admin.ts with esbuild, content-hashed under /_assets/
//   - copies web/public/* verbatim
//   - writes manifest.json mapping logical names to hashed URLs
//   - precompresses every text asset to .gz and .br so the server never
//     compresses static files at request time
//
// Run from the repo root: `go run ./tools/assets` (or `go generate ./...`).
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/evanw/esbuild/pkg/api"
)

const (
	outDir    = "internal/assets/dist"
	publicDir = "web/public"
)

// Files in web/public that must not ship (data now lives in SQLite).
var skipPublic = map[string]bool{"quotes.json": true}

var compressible = map[string]bool{
	".css": true, ".js": true, ".svg": true, ".json": true, ".webmanifest": true,
	".txt": true, ".xml": true, ".html": true, ".map": true,
}

// chdirRoot moves to the module root so the tool works from `go generate`
// (which runs in the package directory) as well as from the repo root.
func chdirRoot() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if err := os.Chdir(dir); err != nil {
				log.Fatal(err)
			}
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			log.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func main() {
	log.SetFlags(0)
	chdirRoot()

	if err := os.RemoveAll(outDir); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(outDir, "_assets"), 0o755); err != nil {
		log.Fatal(err)
	}

	manifest := map[string]string{}

	res := api.Build(api.BuildOptions{
		EntryPoints:       []string{"web/css/main.css", "web/ts/main.ts", "web/ts/admin.ts"},
		Bundle:            true,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Format:            api.FormatESModule,
		Target:            api.ES2020,
		Engines: []api.Engine{
			{Name: api.EngineChrome, Version: "111"},
			{Name: api.EngineFirefox, Version: "113"},
			{Name: api.EngineSafari, Version: "16.4"},
		},
		External:      []string{"/fonts/*", "/images/*", "/icons/*"},
		EntryNames:    "[name].[hash]",
		Outdir:        filepath.Join(outDir, "_assets"),
		LegalComments: api.LegalCommentsNone,
		Write:         false,
		LogLevel:      api.LogLevelWarning,
	})
	if len(res.Errors) > 0 {
		for _, e := range res.Errors {
			log.Printf("esbuild: %s", e.Text)
		}
		os.Exit(1)
	}
	for _, f := range res.OutputFiles {
		if err := os.WriteFile(f.Path, f.Contents, 0o644); err != nil {
			log.Fatal(err)
		}
		absOut, _ := filepath.Abs(outDir)
		rel, _ := filepath.Rel(absOut, f.Path)
		url := "/" + filepath.ToSlash(rel)
		// "main.<hash>.js" → "main.js"
		base := filepath.Base(f.Path)
		name := base[:strings.IndexByte(base, '.')] + filepath.Ext(base)
		manifest[name] = url
		log.Printf("bundle  %-40s %6.1f KB", url, float64(len(f.Contents))/1024)
	}

	if err := copyTree(publicDir, outDir); err != nil {
		log.Fatal(err)
	}

	mj, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "manifest.json"), mj, 0o644); err != nil {
		log.Fatal(err)
	}

	n, err := precompress(outDir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("precompressed %d files", n)
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if skipPublic[filepath.ToSlash(rel)] {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

func precompress(root string) (int, error) {
	n := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !compressible[strings.ToLower(filepath.Ext(p))] || filepath.Base(p) == "manifest.json" && filepath.Dir(p) == root {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if len(raw) < 512 {
			return nil
		}

		var gz bytes.Buffer
		gw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
		gw.Write(raw)
		gw.Close()

		var br bytes.Buffer
		bw := brotli.NewWriterLevel(&br, brotli.BestCompression)
		bw.Write(raw)
		bw.Close()

		// Only keep variants that actually save bytes.
		if gz.Len() < len(raw) {
			if err := os.WriteFile(p+".gz", gz.Bytes(), 0o644); err != nil {
				return err
			}
		}
		if br.Len() < len(raw) {
			if err := os.WriteFile(p+".br", br.Bytes(), 0o644); err != nil {
				return err
			}
		}
		n++
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("precompress: %w", err)
	}
	return n, nil
}
