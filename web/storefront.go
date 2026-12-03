package web

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
)

// The production image ships the Vite build. A Go-only checkout can still
// run the HTML shop without installing Node.
func registerStorefront(mux *http.ServeMux, files fs.FS) error {
	index, err := fs.ReadFile(files, "index.html")
	if errors.Is(err, fs.ErrNotExist) {
		mux.HandleFunc("GET /{$}", redirectToShop)
		return nil
	}
	if err != nil {
		return fmt.Errorf("read storefront build: %w", err)
	}

	assets, err := fs.Sub(files, "assets")
	if err != nil {
		return fmt.Errorf("open storefront assets: %w", err)
	}
	mux.Handle("GET /store/assets/", http.StripPrefix("/store/assets/", http.FileServerFS(assets)))
	mux.HandleFunc("GET /store/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, files, "manifest.webmanifest")
	})
	mux.HandleFunc("GET /store/service-worker.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, files, "service-worker.js")
	})
	mux.HandleFunc("GET /store/offline.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "offline.html")
	})
	mux.Handle("GET /store/icons/", http.StripPrefix("/store/", http.FileServerFS(files)))
	mux.HandleFunc("GET /store/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(index)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/store/", http.StatusSeeOther)
	})
	return nil
}
