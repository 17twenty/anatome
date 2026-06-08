package staticgen_test

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/17twenty/anatome/internal/config"
	"github.com/17twenty/anatome/internal/staticgen"
)

// createTestPhotos creates simple solid-color JPEG test images in a temp directory.
func createTestPhotos(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < n; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 64, 48))
		c := color.RGBA{R: uint8(40 * i), G: 120, B: 200, A: 255}
		for y := 0; y < 48; y++ {
			for x := 0; x < 64; x++ {
				img.Set(x, y, c)
			}
		}
		path := filepath.Join(dir, fmt.Sprintf("photo%02d.jpg", i+1))
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create test photo: %v", err)
		}
		if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 80}); err != nil {
			f.Close()
			t.Fatalf("encode test photo: %v", err)
		}
		f.Close()
	}
	return dir
}

func TestStaticGenRun_CreatesOutput(t *testing.T) {
	srcDir := createTestPhotos(t, 3)
	outDir := t.TempDir()

	cfg := &config.StaticConfig{
		Album:      "Test Album",
		Date:       "2026-01-01",
		Path:       srcDir,
		OutputPath: outDir,
		BasePath:   "/",
	}

	if err := staticgen.Run(cfg); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// Check manifest exists and is valid.
	manifestPath := filepath.Join(outDir, "anatome-static-manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m struct {
		Generator string `json:"generator"`
		Version   int    `json:"version"`
		Albums    []struct {
			Slug       string `json:"slug"`
			Title      string `json:"title"`
			PhotoCount int    `json:"photo_count"`
		} `json:"albums"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if m.Generator != "anatome" {
		t.Errorf("manifest generator = %q, want %q", m.Generator, "anatome")
	}
	if len(m.Albums) != 1 {
		t.Fatalf("manifest albums count = %d, want 1", len(m.Albums))
	}
	if got, want := m.Albums[0].Slug, "test-album"; got != want {
		t.Errorf("slug = %q, want %q", got, want)
	}
	if m.Albums[0].PhotoCount != 3 {
		t.Errorf("photo_count = %d, want 3", m.Albums[0].PhotoCount)
	}

	// Check that album HTML exists.
	albumHTML := filepath.Join(outDir, "albums", "test-album", "index.html")
	if _, err := os.Stat(albumHTML); err != nil {
		t.Errorf("album index.html missing: %v", err)
	}

	// Verify no api/v1 calls in output.
	err = filepath.Walk(outDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if contains(content, "/api/v1") {
			t.Errorf("file %q contains /api/v1 references", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk output dir: %v", err)
	}
}

func TestStaticGenRun_SecondAlbumAdded(t *testing.T) {
	srcDir := createTestPhotos(t, 2)
	outDir := t.TempDir()

	cfgA := &config.StaticConfig{
		Album:      "Album A",
		Date:       "2026-01-01",
		Path:       srcDir,
		OutputPath: outDir,
		BasePath:   "/",
	}
	if err := staticgen.Run(cfgA); err != nil {
		t.Fatalf("Run album A: %v", err)
	}

	cfgB := &config.StaticConfig{
		Album:      "Album B",
		Date:       "2026-02-01",
		Path:       srcDir,
		OutputPath: outDir,
		BasePath:   "/",
	}
	if err := staticgen.Run(cfgB); err != nil {
		t.Fatalf("Run album B: %v", err)
	}

	// Both albums should be in the manifest.
	data, _ := os.ReadFile(filepath.Join(outDir, "anatome-static-manifest.json"))
	var m struct {
		Albums []struct{ Slug string } `json:"albums"`
	}
	_ = json.Unmarshal(data, &m)
	if len(m.Albums) != 2 {
		t.Errorf("expected 2 albums in manifest, got %d", len(m.Albums))
	}
}

func TestStaticGenRun_DuplicateSlugFailsWithoutForce(t *testing.T) {
	srcDir := createTestPhotos(t, 1)
	outDir := t.TempDir()

	cfg := &config.StaticConfig{
		Album:      "My Album",
		Date:       "2026-01-01",
		Path:       srcDir,
		OutputPath: outDir,
		BasePath:   "/",
	}
	if err := staticgen.Run(cfg); err != nil {
		t.Fatalf("first run: %v", err)
	}
	// Second run without --force must fail.
	if err := staticgen.Run(cfg); err == nil {
		t.Error("expected error on duplicate slug without --force, got nil")
	}
	// Second run WITH --force must succeed.
	cfg.Force = true
	if err := staticgen.Run(cfg); err != nil {
		t.Errorf("run with --force: %v", err)
	}
}

func contains(data []byte, s string) bool {
	for i := 0; i <= len(data)-len(s); i++ {
		if string(data[i:i+len(s)]) == s {
			return true
		}
	}
	return false
}
