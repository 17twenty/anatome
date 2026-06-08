// Package store provides database access for users, sessions, and settings
// used by the Anatome dynamic serving mode.
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// Store wraps a database handle with typed accessors.
type Store struct {
	db *sql.DB
}

// New returns a Store backed by the given database.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// DB exposes the underlying database handle for callers that need raw access.
func (s *Store) DB() *sql.DB {
	return s.db
}

// NewID returns a random opaque ID with the given prefix, e.g. "usr_ab12…".
func NewID(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// ---- Users ----

// User represents a row in the users table.
type User struct {
	ID           string
	Email        string
	Name         string
	Slug         string
	PasswordHash string
	Role         string
	CreatedAt    string
	UpdatedAt    string
}

// CreateUser inserts a new user and returns it.
func (s *Store) CreateUser(email, name, slug, passwordHash, role string) (*User, error) {
	now := nowRFC3339()
	u := &User{
		ID:           NewID("usr"),
		Email:        email,
		Name:         name,
		Slug:         slug,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	_, err := s.db.Exec(`
		INSERT INTO users (id, email, name, slug, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Email, u.Name, u.Slug, u.PasswordHash, u.Role, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}
	return u, nil
}

// UserByEmail looks up an active user by email.
func (s *Store) UserByEmail(email string) (*User, error) {
	return s.scanUser(s.db.QueryRow(`
		SELECT id, email, name, slug, password_hash, role, created_at, updated_at
		FROM users WHERE email = ? AND deleted_at IS NULL`, email))
}

// UserByID looks up an active user by ID.
func (s *Store) UserByID(id string) (*User, error) {
	return s.scanUser(s.db.QueryRow(`
		SELECT id, email, name, slug, password_hash, role, created_at, updated_at
		FROM users WHERE id = ? AND deleted_at IS NULL`, id))
}

func (s *Store) scanUser(row *sql.Row) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Slug, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	return &u, nil
}

// SlugTaken reports whether a user slug already exists.
func (s *Store) SlugTaken(slug string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE slug = ?`, slug).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("count slug: %w", err)
	}
	return n > 0, nil
}

// EmailTaken reports whether a user email already exists.
func (s *Store) EmailTaken(email string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("count email: %w", err)
	}
	return n > 0, nil
}

// CountUsers returns the number of users (used to detect first-run setup).
func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

// AdminExists reports whether at least one admin user exists.
func (s *Store) AdminExists() (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin' AND deleted_at IS NULL`).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("count admins: %w", err)
	}
	return n > 0, nil
}

// ---- Sessions ----

// CreateSession stores a session for a user and returns the plaintext token.
// Only the SHA-256 hash of the token is persisted.
func (s *Store) CreateSession(userID, tokenHash string, ttl time.Duration) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		NewID("ses"), userID, tokenHash,
		now.Add(ttl).Format(time.RFC3339), now.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

// UserBySessionToken returns the user for a non-expired session token hash.
func (s *Store) UserBySessionToken(tokenHash string) (*User, error) {
	row := s.db.QueryRow(`
		SELECT u.id, u.email, u.name, u.slug, u.password_hash, u.role, u.created_at, u.updated_at
		FROM sessions sn
		JOIN users u ON u.id = sn.user_id
		WHERE sn.token_hash = ?
		  AND sn.expires_at > ?
		  AND u.deleted_at IS NULL`,
		tokenHash, nowRFC3339(),
	)
	return s.scanUser(row)
}

// DeleteSession removes a session by its token hash (logout).
func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// ---- Settings ----

// SetSetting upserts a key/value setting.
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`
		INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, nowRFC3339(),
	)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}

// GetSetting returns a setting value or ("", ErrNotFound).
func (s *Store) GetSetting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return v, nil
}

// GetSettingDefault returns a setting value or the provided default.
func (s *Store) GetSettingDefault(key, def string) string {
	v, err := s.GetSetting(key)
	if err != nil {
		return def
	}
	return v
}
