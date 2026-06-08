#!/bin/bash
# Run this script from the anatome project directory to initialize git and make the first commit.
set -e

cd /Users/nickglynn/Projects/claude-code/anatome

# Kill any stuck anatome server processes
pkill -f "anatome serve" 2>/dev/null || true

# Initialize git if not already done
if [ ! -d .git ]; then
  git init
  git branch -M main
fi

# Build the binary to verify everything compiles
echo "Building binary..."
go build -o bin/anatome ./cmd/anatome
echo "Build OK: $(ls -lh bin/anatome | awk '{print $5}')"

# Run tests
echo "Running tests..."
go test ./...
echo "Tests passed."

# Stage and commit
git add -A
git commit -m "feat: Milestone 1+2 — CLI skeleton, serve mode, static generator, and tests

- cmd/anatome: explicit serve and static subcommands
- internal/config: flag parsing for both modes (serve does not parse static flags)
- internal/db: SQLite open + embedded migrations (serve mode only)
- internal/httpserver: Gorilla Mux server, /healthz, embedded frontend SPA handler
- internal/staticgen: static album generator — no SQLite, no HTTP server
  - reads images from --path, generates thumb/display/large derivatives
  - produces index.html, album index.html, assets (CSS+JS), and manifest
  - lightbox JS has zero /api/v1/* calls
  - re-running with same output-path adds albums without removing existing ones
  - --force required to overwrite existing album slug
- internal/staticgen/staticgen_test.go: tests for core acceptance criteria
- Taskfile.yml: dev, build, build:fast, build:web, test, static:sample, clean
- testdata/sample-album: 5 sample JPEG images for testing
- .gitignore, README.md"

echo "Done. Git log:"
git log --oneline
