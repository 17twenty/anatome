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
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/17twenty/anatome/internal/api"
	"github.com/17twenty/anatome/internal/config"
	"github.com/17twenty/anatome/internal/db"
	"github.com/17twenty/anatome/internal/store"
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

	// API dependencies.
	st := store.New(database)
	secure := strings.HasPrefix(strings.ToLower(cfg.BaseURL), "https://")
	apiSrv := api.New(st, cfg.BaseURL, secure)

	// API routes under /api/v1/.
	apiRouter := r.PathPrefix("/api/v1").Subrouter()
	// Load the current user (if any) on every API request.
	apiRouter.Use(apiSrv.Authenticate)
	// CSRF protection for cookie-auth mutating browser requests.
	apiRouter.Use(csrfMiddleware)

	// Setup.
	apiRouter.HandleFunc("/setup", apiSrv.HandleSetupStatus).Methods(http.MethodGet)
	apiRouter.HandleFunc("/setup", apiSrv.HandleSetup).Methods(http.MethodPost)

	// Session.
	apiRouter.HandleFunc("/session", apiSrv.HandleLogin).Methods(http.MethodPost)
	apiRouter.HandleFunc("/session", apiSrv.HandleLogout).Methods(http.MethodDelete)

	// Current user.
	apiRouter.HandleFunc("/users/me", apiSrv.HandleMe).Methods(http.MethodGet)

	// Slug availability.
	apiRouter.HandleFunc("/slug-check", apiSrv.HandleSlugCheck).Methods(http.MethodGet)

	// Serve the embedded React SPA for all non-API routes.
	r.PathPrefix("/").Handler(newSPAHandler())

	return r
}

// csrfMiddleware enforces a same-origin check for state-changing API requests.
// For cookie-authenticated browser calls, mutating requests (POST/PUT/PATCH/
// DELETE) must send an Origin or Referer header matching the request host. This
// is a lightweight defence; a token-based scheme can layer on later.
func csrfMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if !sameOrigin(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]map[string]string{
				"error": {"code": "csrf", "message": "Cross-origin request rejected."},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin checks that the Origin/Referer header host matches the request
// host. Requests with no Origin and no Referer (e.g. curl, native API clients)
// are allowed because they are not subject to browser CSRF.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	if origin == "" {
		return true
	}
	// Strip scheme.
	if i := strings.Index(origin, "://"); i >= 0 {
		origin = origin[i+3:]
	}
	// Strip path.
	if i := strings.IndexByte(origin, '/'); i >= 0 {
		origin = origin[:i]
	}
	return origin == r.Host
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
