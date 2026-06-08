# Anatome

Self-hosted photo sharing — a polished private/public album site.

## Two modes

```bash
# Dynamic serving mode — long-running web app with SQLite
anatome serve --addr=":8080" --db="./data/anatome.sqlite" --media="./data/media"

# Static generation mode — no server, no SQLite
anatome static --album="Meyer Family Weekend" --date="2026-01-01" \
               --path=/path/to/photos --output-path=./dist
```

## Development

Requires Go 1.22+ and Node.js 18+ (for frontend).

```bash
# Install task runner
brew install go-task

# Run all tests
task test

# Build the binary (builds frontend first)
task build

# Quick binary build (skips frontend rebuild)
task build:fast

# Generate a sample static album
task static:sample
```

## Project layout

```
cmd/anatome/          # Main CLI entry point
internal/
  config/             # CLI flag parsing for serve and static modes
  db/                 # SQLite open + migrations (serve mode only)
  httpserver/         # HTTP server and router (serve mode only)
  staticgen/          # Static album generator (static mode only)
  migrations/         # SQL migration files (reference copies)
web/                  # React frontend (serve mode)
embedded/             # Built frontend assets (embedded in binary)
testdata/             # Sample images for testing
```

## Static generation output

```
dist/
  index.html                         # Album listing
  albums/{slug}/index.html           # Album page with photo grid + lightbox
  assets/anatome.css                 # Shared styles
  assets/anatome.js                  # Lightbox JS (no API calls)
  media/{slug}/thumb/{id}.jpg        # 480px thumbnails
  media/{slug}/display/{id}.jpg      # 1600px display images
  media/{slug}/large/{id}.jpg        # 2560px large images
  anatome-static-manifest.json       # Album registry
```

Static output deploys to any static host. Re-run with a different `--album` and the same `--output-path` to add another album without touching the first.
