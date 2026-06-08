package httpserver

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/17twenty/anatome/internal/config"
	"github.com/17twenty/anatome/internal/db"
)

//go:embed frontend
var frontendFS embed.FS

// Run starts the Anatome dynamic serving mode HTTP server and blocks until the
// process receives SIGINT or SIGTERM.
func Run(cfg *config.ServeConfig) error {
	// Open / create the SQLite database and run migrations.
	database, err := db.Open(cfg.DB)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	// Ensure media directories exist.
	for _, sub := range []string{"originals", "derived"} {
		dir := cfg.Media + "/" + sub
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create media dir %q: %w", dir, err)
		}
	}

	// Build the router.
	r := buildRouter(cfg, database)

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		fmt.Println("\nanatome: shutting down…")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	fmt.Printf("anatome serve: listening on %s\n", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func buildRouter(cfg *config.ServeConfig, database *sql.DB) *mux.Router {
	r := mux.NewRouter()

	// Health check — no auth required.
	r.HandleFunc("/healthz", handleHealthz).Methods(http.MethodGet)

	// API routes under /api/v1/ — populated in later milestones.
	api := r.PathPrefix("/api/v1").Subrouter()
	_ = api
	_ = database
	_ = cfg

	// Serve the embedded React SPA for all non-API routes.
	r.PathPrefix("/").Handler(newSPAHandler())

	return r
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// newSPAHandler serves the embedded frontend assets. Paths that don't match a
// static file fall back to index.html so the React Router handles them.
func newSPAHandler() http.Handler {
	sub, err := fs.Sub(frontendFS, "frontend")
	if err != nil {
		panic(fmt.Sprintf("embedded frontend FS error: %v", err))
	}
	fileServer := http.FileServer(http.FS(sub))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			serveIndex(w, r, sub)
			return
		}
		// Strip leading slash before probing the FS.
		target := path[1:]
		if _, err := fs.Stat(sub, target); err != nil {
			// File not found — serve index.html for SPA routing.
			serveIndex(w, r, sub)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, sub fs.FS) {
	data, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		http.Error(w, "frontend index.html not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}
