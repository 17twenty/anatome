// Package api implements the JSON HTTP handlers for the Anatome dynamic
// serving mode, including first-run setup, session auth, and slug validation.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/17twenty/anatome/internal/auth"
	"github.com/17twenty/anatome/internal/store"
)

const (
	sessionCookieName = "anatome_session"
	sessionTTL        = 30 * 24 * time.Hour
)

type ctxKey int

const userCtxKey ctxKey = 0

// Server holds dependencies for the API handlers.
type Server struct {
	Store   *store.Store
	BaseURL string
	// Secure controls whether session cookies set the Secure flag. It should be
	// true when the site is served over HTTPS.
	Secure bool
}

// New returns an API server. secure should be true when base URL is HTTPS.
func New(st *store.Store, baseURL string, secure bool) *Server {
	return &Server{Store: st, BaseURL: baseURL, Secure: secure}
}

// ---- Error helpers ----

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, msg string, fields map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]apiError{
		"error": {Code: code, Message: msg, Fields: fields},
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ---- Public user view ----

type userView struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Role  string `json:"role"`
}

func toUserView(u *store.User) userView {
	return userView{ID: u.ID, Email: u.Email, Name: u.Name, Slug: u.Slug, Role: u.Role}
}

// ---- Setup ----

// HandleSetupStatus reports whether first-run setup is still required.
// GET /api/v1/setup
func (s *Server) HandleSetupStatus(w http.ResponseWriter, r *http.Request) {
	exists, err := s.Store.AdminExists()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not check setup status.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"setup_needed": !exists})
}

type setupRequest struct {
	SiteName              string `json:"site_name"`
	AdminName             string `json:"admin_name"`
	AdminEmail            string `json:"admin_email"`
	AdminPassword         string `json:"admin_password"`
	AdminSlug             string `json:"admin_slug"`
	BaseURL               string `json:"base_url"`
	AllowUserAlbums       bool   `json:"allow_user_albums"`
	AllowPublicSearchable bool   `json:"allow_public_searchable"`
}

// HandleSetup creates the first admin user and persists site settings.
// It is only available while no admin exists.
// POST /api/v1/setup
func (s *Server) HandleSetup(w http.ResponseWriter, r *http.Request) {
	exists, err := s.Store.AdminExists()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not check setup status.", nil)
		return
	}
	if exists {
		writeError(w, http.StatusForbidden, "setup_complete", "Setup has already been completed.", nil)
		return
	}

	var req setupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body is not valid JSON.", nil)
		return
	}

	fields := map[string]string{}
	req.AdminName = strings.TrimSpace(req.AdminName)
	req.AdminEmail = strings.ToLower(strings.TrimSpace(req.AdminEmail))
	req.AdminSlug = strings.ToLower(strings.TrimSpace(req.AdminSlug))

	if req.AdminName == "" {
		fields["admin_name"] = "required"
	}
	if !validEmail(req.AdminEmail) {
		fields["admin_email"] = "invalid"
	}
	if len(req.AdminPassword) < 8 {
		fields["admin_password"] = "too_short"
	}
	if reason := auth.ValidateSlug(req.AdminSlug); reason != "" {
		fields["admin_slug"] = reason
	}
	if len(fields) > 0 {
		writeError(w, http.StatusBadRequest, "validation", "Please correct the highlighted fields.", fields)
		return
	}

	hash, err := auth.HashPassword(req.AdminPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not hash password.", nil)
		return
	}

	u, err := s.Store.CreateUser(req.AdminEmail, req.AdminName, req.AdminSlug, hash, "admin")
	if err != nil {
		writeError(w, http.StatusConflict, "create_failed", "Could not create admin (email or slug may be taken).", nil)
		return
	}

	// Persist site settings.
	siteName := strings.TrimSpace(req.SiteName)
	if siteName == "" {
		siteName = "Anatome"
	}
	_ = s.Store.SetSetting("site_name", siteName)
	if req.BaseURL != "" {
		_ = s.Store.SetSetting("base_url", req.BaseURL)
	}
	_ = s.Store.SetSetting("allow_user_albums", boolToStr(req.AllowUserAlbums))
	_ = s.Store.SetSetting("allow_public_searchable", boolToStr(req.AllowPublicSearchable))

	// Issue a session so the admin is logged in immediately.
	if err := s.issueSession(w, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not start session.", nil)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"user": toUserView(u)})
}

// ---- Session (login / logout / current user) ----

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// HandleLogin authenticates an email/password and starts a session.
// POST /api/v1/session
func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body is not valid JSON.", nil)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	u, err := s.Store.UserByEmail(req.Email)
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		// Do not reveal whether the email exists.
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Incorrect email or password.", nil)
		return
	}

	if err := s.issueSession(w, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not start session.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toUserView(u)})
}

// HandleLogout destroys the current session.
// DELETE /api/v1/session
func (s *Server) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		_ = s.Store.DeleteSession(auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.Secure,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// HandleMe returns the currently authenticated user.
// GET /api/v1/users/me
func (s *Server) HandleMe(w http.ResponseWriter, r *http.Request) {
	u := UserFromContext(r.Context())
	if u == nil {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "You must be signed in.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toUserView(u)})
}

// ---- Slug check ----

// HandleSlugCheck reports whether a profile slug is available.
// GET /api/v1/slug-check?slug=...
func (s *Server) HandleSlugCheck(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("slug")))
	if reason := auth.ValidateSlug(slug); reason != "" {
		writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "available": false, "reason": reason})
		return
	}
	taken, err := s.Store.SlugTaken(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Could not check slug.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "available": !taken})
}

// ---- Session middleware ----

// Authenticate is middleware that loads the user from the session cookie (if
// present and valid) and stores it in the request context. It does not reject
// unauthenticated requests; use RequireAuth for that.
func (s *Server) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookieName)
		if err == nil && c.Value != "" {
			if u, err := s.Store.UserBySessionToken(auth.HashToken(c.Value)); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userCtxKey, u))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth is middleware that rejects requests without an authenticated user.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFromContext(r.Context()) == nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "You must be signed in.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// UserFromContext returns the authenticated user, or nil.
func UserFromContext(ctx context.Context) *store.User {
	u, _ := ctx.Value(userCtxKey).(*store.User)
	return u
}

// ---- Internal helpers ----

func (s *Server) issueSession(w http.ResponseWriter, userID string) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err := s.Store.CreateSession(userID, auth.HashToken(token), sessionTTL); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.Secure,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func validEmail(e string) bool {
	at := strings.IndexByte(e, '@')
	if at <= 0 || at == len(e)-1 {
		return false
	}
	dot := strings.LastIndexByte(e, '.')
	return dot > at+1 && dot < len(e)-1
}
