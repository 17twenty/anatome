package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/17twenty/anatome/internal/api"
	"github.com/17twenty/anatome/internal/db"
	"github.com/17twenty/anatome/internal/store"
)

func newTestServer(t *testing.T) *api.Server {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.sqlite")
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return api.New(store.New(database), "http://localhost", false)
}

func doJSON(t *testing.T, h http.HandlerFunc, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != nil {
		b, _ := json.Marshal(body)
		r = httptest.NewRequest(method, target, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func TestSetupFlow(t *testing.T) {
	s := newTestServer(t)

	// Setup needed initially.
	w := doJSON(t, s.HandleSetupStatus, http.MethodGet, "/api/v1/setup", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("setup status code = %d", w.Code)
	}
	var status struct {
		SetupNeeded bool `json:"setup_needed"`
	}
	json.Unmarshal(w.Body.Bytes(), &status)
	if !status.SetupNeeded {
		t.Fatal("expected setup_needed=true initially")
	}

	// Create admin.
	w = doJSON(t, s.HandleSetup, http.MethodPost, "/api/v1/setup", map[string]any{
		"site_name":      "Test",
		"admin_name":     "Admin",
		"admin_email":    "admin@example.com",
		"admin_password": "supersecret",
		"admin_slug":     "adminuser",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("setup create code = %d, body=%s", w.Code, w.Body.String())
	}
	// Should set a session cookie.
	if len(w.Result().Cookies()) == 0 {
		t.Error("expected session cookie after setup")
	}

	// Setup no longer needed.
	w = doJSON(t, s.HandleSetupStatus, http.MethodGet, "/api/v1/setup", nil)
	json.Unmarshal(w.Body.Bytes(), &status)
	if status.SetupNeeded {
		t.Error("expected setup_needed=false after admin creation")
	}

	// Second setup forbidden.
	w = doJSON(t, s.HandleSetup, http.MethodPost, "/api/v1/setup", map[string]any{
		"admin_name":     "Other",
		"admin_email":    "other@example.com",
		"admin_password": "supersecret",
		"admin_slug":     "otheruser",
	})
	if w.Code != http.StatusForbidden {
		t.Errorf("second setup code = %d, want 403", w.Code)
	}
}

func TestSetupValidation(t *testing.T) {
	s := newTestServer(t)
	w := doJSON(t, s.HandleSetup, http.MethodPost, "/api/v1/setup", map[string]any{
		"admin_name":     "",
		"admin_email":    "not-an-email",
		"admin_password": "short",
		"admin_slug":     "ADMIN",
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("validation code = %d, want 400", w.Code)
	}
	if !strings.Contains(w.Body.String(), "validation") {
		t.Errorf("expected validation error, got %s", w.Body.String())
	}
}

func TestLoginAndMe(t *testing.T) {
	s := newTestServer(t)

	// Create admin first.
	doJSON(t, s.HandleSetup, http.MethodPost, "/api/v1/setup", map[string]any{
		"admin_name":     "Admin",
		"admin_email":    "admin@example.com",
		"admin_password": "supersecret",
		"admin_slug":     "adminuser",
	})

	// Bad login.
	w := doJSON(t, s.HandleLogin, http.MethodPost, "/api/v1/session", map[string]any{
		"email": "admin@example.com", "password": "wrong",
	})
	if w.Code != http.StatusUnauthorized {
		t.Errorf("bad login code = %d, want 401", w.Code)
	}

	// Good login.
	w = doJSON(t, s.HandleLogin, http.MethodPost, "/api/v1/session", map[string]any{
		"email": "admin@example.com", "password": "supersecret",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("login code = %d", w.Code)
	}
	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie after login")
	}

	// /me without auth → 401.
	w = doJSON(t, s.HandleMe, http.MethodGet, "/api/v1/users/me", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("me without auth code = %d, want 401", w.Code)
	}

	// /me with session via Authenticate middleware.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	r.AddCookie(cookies[0])
	w2 := httptest.NewRecorder()
	s.Authenticate(http.HandlerFunc(s.HandleMe)).ServeHTTP(w2, r)
	if w2.Code != http.StatusOK {
		t.Fatalf("me with auth code = %d, body=%s", w2.Code, w2.Body.String())
	}
	if !strings.Contains(w2.Body.String(), "admin@example.com") {
		t.Errorf("expected user email in /me response, got %s", w2.Body.String())
	}
}

func TestSlugCheck(t *testing.T) {
	s := newTestServer(t)

	// Reserved slug.
	w := doJSON(t, s.HandleSlugCheck, http.MethodGet, "/api/v1/slug-check?slug=admin", nil)
	if !strings.Contains(w.Body.String(), `"available":false`) {
		t.Errorf("reserved slug should be unavailable, got %s", w.Body.String())
	}

	// Available slug.
	w = doJSON(t, s.HandleSlugCheck, http.MethodGet, "/api/v1/slug-check?slug=micheal", nil)
	if !strings.Contains(w.Body.String(), `"available":true`) {
		t.Errorf("micheal should be available, got %s", w.Body.String())
	}

	// Create user with that slug, then it becomes unavailable.
	doJSON(t, s.HandleSetup, http.MethodPost, "/api/v1/setup", map[string]any{
		"admin_name":     "Micheal",
		"admin_email":    "m@example.com",
		"admin_password": "supersecret",
		"admin_slug":     "micheal",
	})
	w = doJSON(t, s.HandleSlugCheck, http.MethodGet, "/api/v1/slug-check?slug=micheal", nil)
	if !strings.Contains(w.Body.String(), `"available":false`) {
		t.Errorf("taken slug should be unavailable, got %s", w.Body.String())
	}
}
