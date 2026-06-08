// Package staticgen implements the `anatome static` command.
// It reads a folder of photos, generates thumbnail/display/large derivatives,
// and produces a browsable static HTML site in the output path.
// It does NOT start a web server and does NOT open SQLite.
package staticgen

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/17twenty/anatome/internal/config"
	"github.com/17twenty/anatome/internal/media"
)

const manifestFilename = "anatome-static-manifest.json"

// Manifest tracks all generated static albums in an output directory.
type Manifest struct {
	Generator string          `json:"generator"`
	Version   int             `json:"version"`
	Albums    []ManifestAlbum `json:"albums"`
}

// ManifestAlbum holds metadata about one generated album.
type ManifestAlbum struct {
	Slug                  string    `json:"slug"`
	Title                 string    `json:"title"`
	Date                  string    `json:"date"`
	Description           string    `json:"description"`
	SourcePathFingerprint string    `json:"source_path_fingerprint"`
	PhotoCount            int       `json:"photo_count"`
	GeneratedAt           time.Time `json:"generated_at"`
}

// photoInfo holds info about one source photo.
type photoInfo struct {
	id        string // stable ID derived from relative path hash
	srcPath   string // absolute path to source file
	relPath   string // relative path within source folder
	ext       string // lowercase extension including dot
	width     int    // oriented display width (px)
	height    int    // oriented display height (px)
	dlFormat  string // download derivative format: "png" or "jpg"
}

// Run executes the static generation command.
func Run(cfg *config.StaticConfig) error {
	// Derive slug from album title if not provided.
	slug := cfg.Slug
	if slug == "" {
		slug = slugify(cfg.Album)
	}
	if slug == "" {
		return fmt.Errorf("could not derive a valid slug from album title %q; use --slug", cfg.Album)
	}

	outPath := cfg.OutputPath
	albumOutDir := filepath.Join(outPath, "albums", slug)
	mediaOutDir := filepath.Join(outPath, "media", slug)

	// Load or initialise manifest.
	manifest, err := loadManifest(outPath)
	if err != nil {
		return fmt.Errorf("load manifest: %w", err)
	}

	// Check for existing album with same slug.
	existingIdx := -1
	for i, a := range manifest.Albums {
		if a.Slug == slug {
			existingIdx = i
			break
		}
	}
	if existingIdx >= 0 && !cfg.Force {
		return fmt.Errorf(
			"album %q already exists in %q; use --force to overwrite",
			slug, outPath,
		)
	}

	// Collect and sort source photos.
	photos, err := collectPhotos(cfg.Path)
	if err != nil {
		return fmt.Errorf("collect photos from %q: %w", cfg.Path, err)
	}
	if len(photos) == 0 {
		return fmt.Errorf("no supported image files found in %q", cfg.Path)
	}

	// Source path fingerprint (hash of sorted relative paths).
	fingerprint := sourceFingerprint(photos)

	// Clean if requested.
	if cfg.Clean {
		_ = os.RemoveAll(albumOutDir)
		_ = os.RemoveAll(mediaOutDir)
	}

	// Create output directories.
	for _, dir := range []string{
		albumOutDir,
		filepath.Join(mediaOutDir, "thumb"),
		filepath.Join(mediaOutDir, "display"),
		filepath.Join(mediaOutDir, "large"),
		filepath.Join(mediaOutDir, "download"),
		filepath.Join(outPath, "assets"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create dir %q: %w", dir, err)
		}
	}

	// Generate derivatives for each photo via the shared media pipeline.
	fmt.Printf("Processing %d photos…\n", len(photos))
	for i, p := range photos {
		fmt.Printf("  [%d/%d] %s\n", i+1, len(photos), p.relPath)
		updated, err := generateDerivatives(p, mediaOutDir)
		if err != nil {
			return fmt.Errorf("generate derivatives for %q: %w", p.relPath, err)
		}
		photos[i] = updated
	}

	// Write CSS and JS assets.
	if err := writeAssets(outPath); err != nil {
		return fmt.Errorf("write assets: %w", err)
	}

	// Write album HTML page.
	basePath := strings.TrimRight(cfg.BasePath, "/")
	if err := writeAlbumPage(cfg, slug, basePath, photos, albumOutDir); err != nil {
		return fmt.Errorf("write album page: %w", err)
	}

	// Update manifest.
	entry := ManifestAlbum{
		Slug:                  slug,
		Title:                 cfg.Album,
		Date:                  cfg.Date,
		Description:           cfg.Description,
		SourcePathFingerprint: fingerprint,
		PhotoCount:            len(photos),
		GeneratedAt:           time.Now().UTC(),
	}
	if existingIdx >= 0 {
		manifest.Albums[existingIdx] = entry
	} else {
		manifest.Albums = append(manifest.Albums, entry)
	}

	// Sort albums by date descending.
	sort.Slice(manifest.Albums, func(i, j int) bool {
		return manifest.Albums[i].Date > manifest.Albums[j].Date
	})

	// Write landing index.html.
	if err := writeLandingPage(manifest, outPath, basePath); err != nil {
		return fmt.Errorf("write landing page: %w", err)
	}

	// Save manifest.
	if err := saveManifest(outPath, manifest); err != nil {
		return fmt.Errorf("save manifest: %w", err)
	}

	fmt.Printf("✓ Static album %q generated in %q\n", cfg.Album, outPath)
	return nil
}

// collectPhotos scans a directory recursively for supported image files.
func collectPhotos(root string) ([]photoInfo, error) {
	supported := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	}

	var photos []photoInfo
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !supported[ext] {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		id := photoID(rel)
		photos = append(photos, photoInfo{
			id:      id,
			srcPath: path,
			relPath: rel,
			ext:     ext,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Sort by relative path (captures by filename order when EXIF absent).
	sort.Slice(photos, func(i, j int) bool {
		return photos[i].relPath < photos[j].relPath
	})

	return photos, nil
}

// photoID returns a stable short hex ID derived from the relative path.
func photoID(relPath string) string {
	h := sha256.Sum256([]byte(relPath))
	return fmt.Sprintf("%x", h[:8])
}

// sourceFingerprint returns a fingerprint of the photo set.
func sourceFingerprint(photos []photoInfo) string {
	h := sha256.New()
	for _, p := range photos {
		_, _ = h.Write([]byte(p.relPath))
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:8])
}

// generateDerivatives runs the shared media pipeline to produce auto-oriented,
// metadata-free WebP display derivatives (thumb/display/large) plus a
// PNG/JPEG download derivative matching the original's type. It returns an
// updated photoInfo carrying the oriented dimensions and download format.
func generateDerivatives(p photoInfo, mediaOutDir string) (photoInfo, error) {
	info, err := media.DecodeFile(p.srcPath)
	if err != nil {
		return p, err
	}

	// Display derivatives (WebP).
	for _, s := range media.DisplaySizes {
		out := filepath.Join(mediaOutDir, string(s.Name), p.id+".webp")
		resized := media.ResizeToLongest(info.Image, s.Longest)
		if err := writeWebP(out, resized); err != nil {
			return p, fmt.Errorf("write %s: %w", s.Name, err)
		}
	}

	// Download derivative (PNG/JPEG matching original), at full oriented size.
	dlOut := filepath.Join(mediaOutDir, "download", p.id+"."+info.DownloadFormat)
	if err := writeDownload(dlOut, info.Image, info.DownloadFormat); err != nil {
		return p, fmt.Errorf("write download: %w", err)
	}

	p.width = info.Width
	p.height = info.Height
	p.dlFormat = info.DownloadFormat
	return p, nil
}

func writeWebP(outPath string, img image.Image) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return media.EncodeWebP(f, img)
}

func writeDownload(outPath string, img image.Image, format string) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return media.EncodeDownload(f, img, format)
}

// loadManifest reads the manifest from the output path, or returns an empty one.
func loadManifest(outPath string) (*Manifest, error) {
	p := filepath.Join(outPath, manifestFilename)
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return &Manifest{Generator: "anatome", Version: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	return &m, nil
}

// saveManifest writes the manifest JSON to disk.
func saveManifest(outPath string, m *Manifest) error {
	if err := os.MkdirAll(outPath, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outPath, manifestFilename), data, 0o644)
}

// slugify converts a human-readable title into a URL-safe slug.
func slugify(s string) string {
	s = strings.ToLower(s)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// writeAssets writes the shared CSS and minimal JS into outPath/assets/.
func writeAssets(outPath string) error {
	assetDir := filepath.Join(outPath, "assets")
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(assetDir, "anatome.css"), []byte(staticCSS), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(assetDir, "anatome.js"), []byte(staticJS), 0o644)
}

// writeLandingPage writes the root index.html listing all albums.
func writeLandingPage(m *Manifest, outPath, basePath string) error {
	var sb strings.Builder
	sb.WriteString(htmlHead("Anatome — Albums", basePath))
	sb.WriteString(`<body class="page-landing">
<header class="site-header">
  <h1 class="site-title"><a href="` + basePath + `/">Anatome</a></h1>
</header>
<main>
<h2 class="section-title">Albums</h2>
<div class="album-grid">
`)
	for _, a := range m.Albums {
		coverImg := ""
		if a.PhotoCount > 0 {
			// We'll use a placeholder; actual cover is first photo of that album
			coverImg = `<div class="album-cover album-cover--placeholder"></div>`
		}
		sb.WriteString(fmt.Sprintf(`<a class="album-card" href="%s/albums/%s/">
  %s
  <div class="album-card__info">
    <span class="album-card__title">%s</span>
    <span class="album-card__meta">%s · %d photos</span>
  </div>
</a>
`, basePath, a.Slug, coverImg, htmlEscape(a.Title), htmlEscape(a.Date), a.PhotoCount))
	}
	sb.WriteString(`</div>
</main>
</body></html>`)
	return os.WriteFile(filepath.Join(outPath, "index.html"), []byte(sb.String()), 0o644)
}

// writeAlbumPage writes the album index.html.
func writeAlbumPage(cfg *config.StaticConfig, slug, basePath string, photos []photoInfo, albumOutDir string) error {
	var sb strings.Builder
	sb.WriteString(htmlHead(htmlEscape(cfg.Album)+" — Anatome", basePath))
	sb.WriteString(fmt.Sprintf(`<body class="page-album">
<header class="site-header">
  <a class="site-back" href="%s/">← All Albums</a>
</header>
<section class="album-hero">
  <h1 class="album-title">%s</h1>
`, basePath, htmlEscape(cfg.Album)))

	if cfg.Description != "" {
		sb.WriteString(fmt.Sprintf(`  <p class="album-description">%s</p>
`, htmlEscape(cfg.Description)))
	}
	sb.WriteString(fmt.Sprintf(`  <p class="album-meta">%s · %d photos</p>
</section>
<main>
<div class="photo-grid" id="photo-grid">
`, htmlEscape(cfg.Date), len(photos)))

	for i, p := range photos {
		thumbURL := fmt.Sprintf("%s/media/%s/thumb/%s.webp", basePath, slug, p.id)
		displayURL := fmt.Sprintf("%s/media/%s/display/%s.webp", basePath, slug, p.id)
		largeURL := fmt.Sprintf("%s/media/%s/large/%s.webp", basePath, slug, p.id)
		downloadURL := fmt.Sprintf("%s/media/%s/download/%s.%s", basePath, slug, p.id, p.dlFormat)
		sb.WriteString(fmt.Sprintf(`  <div class="photo-item" data-index="%d" data-download="%s">
    <img
      class="photo-thumb"
      src="%s"
      srcset="%s 480w, %s 1600w, %s 2560w"
      sizes="(max-width: 600px) 50vw, 33vw"
      data-display="%s"
      width="%d"
      height="%d"
      alt=""
      loading="lazy"
    />
  </div>
`, i, downloadURL, thumbURL, thumbURL, displayURL, largeURL, displayURL, p.width, p.height))
	}

	sb.WriteString(`</div>
</main>

<!-- Lightbox -->
<div class="lightbox" id="lightbox" hidden>
  <button class="lightbox-close" id="lb-close" aria-label="Close">✕</button>
  <button class="lightbox-prev"  id="lb-prev"  aria-label="Previous">‹</button>
  <button class="lightbox-next"  id="lb-next"  aria-label="Next">›</button>
  <a class="lightbox-download" id="lb-download" href="" download aria-label="Download">⤓</a>
  <button class="lightbox-copy" id="lb-copy" aria-label="Copy to clipboard">⧉</button>
  <div class="lightbox-inner">
    <img class="lightbox-img" id="lb-img" src="" alt="" />
  </div>
</div>

<script src="` + basePath + `/assets/anatome.js"></script>
</body></html>`)

	return os.WriteFile(filepath.Join(albumOutDir, "index.html"), []byte(sb.String()), 0o644)
}

// htmlHead returns a common <head> block.
func htmlHead(title, basePath string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>%s</title>
  <link rel="stylesheet" href="%s/assets/anatome.css" />
</head>
`, title, basePath)
}

// htmlEscape escapes special HTML characters.
func htmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&#34;",
	)
	return r.Replace(s)
}
