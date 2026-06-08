# PRD: Anatome Self-Hosted Photo Sharing

**Product name:** Anatome
**Production domain:** `anatome.curiola.com`
**Primary stack:** Go, Gorilla Mux, React (Vite + TypeScript), SQLite via `modernc.org/sqlite`, single deployable binary with explicit `serve` and `static` operating modes
**Document status:** v1 working spec for automated development loop
**Target release:** v1 self-hosted private/public photo album site

---

## Objective

Anatome is a self-hosted photo-sharing system delivered as a single Go binary with two clearly separate modes: a long-running **`serve`** dynamic web app (SQLite-backed, private-by-default albums with auth, invitations, comments, threaded replies, reactions, `/popular` discovery, and admin settings), and a one-shot **`static`** generator that turns a folder of photos into database-free HTML/CSS/JS album pages in an output directory. Both modes must produce the **same premium, editorial gallery experience** — a static album and a dynamic public album should be visually indistinguishable at first glance, differing only by capability (static hides interactive controls rather than disabling them). v1 is "done" when all seven milestones below are implemented, the React frontend is built and beautiful, and the verification command passes.

The full product detail — personas, user stories, data model, API surface, security/performance/UI direction — is specified in the **Appendix** further down. That detail is normative; the checklist below is the mechanical gate.

---

## Acceptance criteria

### CLI & modes
- [ ] `anatome serve` and `anatome static` are explicit subcommands; `static` never opens SQLite (verified via `static --help` and offline run).
- [ ] `anatome serve` opens/creates SQLite, runs embedded migrations, ensures media dirs, serves embedded React app + `/api/v1/*`.
- [ ] `/healthz` returns 200 in serve mode.
- [ ] Single binary contains the built React frontend and static-generator assets (`go:embed`).

### Image reprocessing (shared by both modes)
- [ ] Adding images in **either** mode reprocesses them through one shared `internal/media` pipeline: decode → read capture-date + EXIF Orientation → auto-rotate/flip pixels upright → re-encode every derivative from decoded pixels.
- [ ] All re-encoded outputs (WebP display derivatives **and** PNG/JPEG download derivative) carry **no metadata**: EXIF, GPS, ICC, XMP, and comment blocks are dropped. Capture-date is read for sorting/storage, then discarded from the output file.
- [ ] A test asserts a derivative produced from a metadata-laden source image contains no EXIF/GPS bytes and is correctly oriented.

### Static generation (Mode B)
- [ ] `anatome static --album --date --path --output-path` creates a browsable static site; re-running with a new album and same output path adds it without removing existing albums.
- [ ] Re-running the same album slug fails safely unless `--force`; `--clean`, `--slug`, `--description`, `--base-path` supported.
- [ ] Display derivatives are **WebP** (`thumb` ≈480px, `display` ≈1600px, `large` ≈2560px) under `media/{slug}/{size}/{photo_id}.webp`; produced via the shared reprocessing pipeline (auto-oriented, all metadata dropped).
- [ ] A **download** derivative is generated for each photo as **EXIF-stripped PNG or JPEG matching the original's type** (PNG→`.png`, JPEG/WebP/GIF→`.jpg`, transparency→`.png`) under `media/{slug}/download/{photo_id}.{png|jpg}`; album pages expose a download/copy-to-clipboard control using it. Raw original bytes are never shipped.
- [ ] Output contains **no `/api/v1/*` calls**, no SQLite, no auth/invite/comment/reaction/`/popular`/admin UI.
- [ ] `anatome-static-manifest.json` tracks generator, version, and per-album slug/title/date/description/fingerprint/photo_count/generated_at.
- [ ] Static album pages use the same gallery layout, typography, responsive `srcset`, and lightbox styling as dynamic public album pages.

### Setup & auth (Mode A)
- [ ] First-run `/setup` creates the first admin; route returns 403/disabled afterward.
- [ ] Slugs validated (lowercase, 3–40, `a-z0-9-`, reserved-slug blocklist, unique); `/api/v1/slug-check` works.
- [ ] Email/password login + logout; server-side sessions with expiry; cookies HttpOnly, SameSite=Lax, Secure when base-url is HTTPS; tokens stored only as hashes.
- [ ] CSRF protection on cookie-auth mutating requests.

### Albums, uploads & viewing (Mode A)
- [ ] Album create/edit/delete with visibility `invite_only` | `public_unlisted` | `public_searchable`; admin always; non-admin only when `allow_user_albums=true`.
- [ ] Multi-file upload validates MIME by content sniffing + max size; stores original; runs the shared reprocessing pipeline to generate auto-oriented, metadata-free WebP thumb/display/large.
- [ ] Protected media routes enforce album visibility; display derivatives are WebP. A **download/copy** endpoint serves an **EXIF-stripped PNG/JPEG matching the original's type**, only when the album has downloads enabled; raw original bytes are never served.
- [ ] Photo metadata editable (title, description, alt, capture date, location); drag-and-drop reorder.
- [ ] Private albums reject unauthorized access (verified by test).

### Invites & signup
- [ ] Email and link invite models (`max_uses`, `expires_at` nullable); `/invite/{token}` validates and routes to signup.
- [ ] Signup (name/email/password/slug) grants intended album/site access transactionally; single-use tokens cannot be reused; invalid/expired fail with a friendly error.

### Comments & reactions
- [ ] Comments on album or photo; one visible level of threaded replies; author edit/delete; admin/owner moderate-delete; sanitized output.
- [ ] Reactions (`like|love|laugh|wow|sad|angry`) on album/photo; one per user per target; change/remove; aggregate counts.

### Popular, profiles & polish
- [ ] `/popular` ranks public-searchable albums by the time-decayed score in the appendix; excludes invite-only and public-unlisted; owner views not counted; window filter today/week/month/all; returns 404/hidden when discovery disabled.
- [ ] Public user profile at `/a/{slug}` lists their public-searchable albums.
- [ ] Activity page notifies owner of comments/replies/reactions on their content.
- [ ] Internal search over accessible/public albums by title/description.

### Frontend (React) — the "beautiful" bar
- [ ] React app (Vite + TS) builds and is embedded; routes implemented: landing/home, `/login`, `/setup`, `/albums/{slug}`, photo lightbox route, `/popular`, `/a/{slug}`, `/activity`, settings.
- [ ] Premium editorial visual style: masonry/quilted grid, lazy-loaded `srcset`, blur/dominant-color placeholders, no CLS (stored dimensions), full-screen lightbox with keyboard + swipe nav and comments/reactions panel, persistent visibility badge.
- [ ] Shared design tokens/components such that a static album and a dynamic public album are visually indistinguishable at first glance.

### Cross-cutting
- [ ] `Taskfile.yml` provides `dev`, `dev:web`, `dev:server`, `static:sample`, `test`, `build:web`, `build`, `clean` (names must exist).
- [ ] Recommended indexes from the appendix exist on the relevant tables.
- [ ] `go vet ./...` clean; `gofmt` clean; `go test ./...` and `web` tests pass.

---

## Verify

```bash
# From repo root. Proves backend builds+tests, frontend builds+tests, and
# static generation produces a browsable, API-free WebP site.
set -e
cd /Users/nickglynn/Projects/claude-code/anatome

# Backend
gofmt -l internal cmd | (! grep .)            # no unformatted files
go vet ./...
go test ./...

# Frontend (build + tests embed into the binary)
( cd web && npm install && npm run build && npm test -- --run )

# Full binary (embeds built React app + static assets)
task build         # produces ./bin/anatome

# Static mode: generate two albums into one output dir, assert invariants
rm -rf /tmp/anatome-dist
./bin/anatome static --album "Album A" --date 2026-01-01 --path ./testdata/sample-album --output-path /tmp/anatome-dist --force
./bin/anatome static --album "Album B" --date 2026-02-01 --path ./testdata/sample-album --output-path /tmp/anatome-dist
test -f /tmp/anatome-dist/albums/album-a/index.html
test -f /tmp/anatome-dist/albums/album-b/index.html
ls /tmp/anatome-dist/media/album-a/thumb/*.webp >/dev/null        # WebP display derivatives
ls /tmp/anatome-dist/media/album-a/download/* >/dev/null          # EXIF-stripped PNG/JPEG download derivatives
! grep -rq "/api/v1" /tmp/anatome-dist                            # no API calls in static output
echo "VERIFY OK"
```

A run is successful only when `VERIFY OK` prints and every Acceptance-criteria box is checkable.

---

## Appendix (normative detail)

The sections below define the product in full. They are authoritative for *how* each acceptance item must behave.

### A. Operating modes

**Mode A — `anatome serve`** (long-running): starts HTTP server; opens/creates SQLite; runs embedded migrations; ensures media dirs; serves embedded React app and `/api/v1/*`; enforces auth, album visibility, invitations, comments, reactions, access lists, admin settings, `/popular`; stores originals + derivatives under `--media`.

```bash
anatome serve --addr=":8080" --db="./data/anatome.sqlite" --media="./data/media" --base-url="https://anatome.curiola.com" --dev=false
```

**Mode B — `anatome static`** (one-shot): reads `--path`; writes a static album into `--output-path`; produces HTML/CSS/JS, WebP thumbnails + display/large images, album metadata, and a landing/index page; re-runnable to add/update albums; maintains `anatome-static-manifest.json`; same visual design as dynamic pages; **no** web server, **no** SQLite, **no** login/signup/comments/replies/reactions/invites/`/popular`/private access/admin/notifications/browser-uploads/protected media.

```bash
anatome static --album="Name" --date="2026-01-01" --path="/path" --output-path="./dist" \
  [--slug s] [--description d] [--force] [--clean] [--base-path /]
```

Static source behavior: recurse `--path` for JPEG/PNG/WebP/GIF; sort by EXIF capture date when available, then filename; stable photo IDs from content/path hash; run every image through the shared reprocessing pipeline (auto-orient, drop all metadata); never copy originals (no `--copy-originals` in v1). Output layout:

```text
./dist/
  index.html
  albums/{slug}/index.html
  assets/anatome.css  assets/anatome.js
  media/{slug}/thumb|display|large/{photo_id}.webp
  media/{slug}/download/{photo_id}.{png|jpg}   # EXIF-stripped, original-type-matched
  anatome-static-manifest.json
```

Shared design contract: static and dynamic album pages share design tokens/components; differences are capability-based (static hides controls, never shows disabled social UI).

### B. Goals / Non-goals
Goals: owner album CRUD; user albums when permitted; public-by-URL albums; invite-only albums with membership; invite via link or email; invite-link signup with custom slug; comments/replies/reactions; exceptional responsive grid + lightbox + keyboard/gesture nav + fast thumbnails; `/popular` with time-decay; `serve` + `static` commands; repeatable static gen; single embedded binary; SQLite next to binary by default with CLI override; Taskfile workflows.
Non-goals v1: native apps; federation/ActivityPub; FB-style feed; facial recognition; AI tagging/edits; payments; multi-tenant SaaS; video transcoding; E2E encryption; external object storage as primary.

### C. Product principles
Private by default; clear sharing state (persistent visibility badge); photo-first UI; fast & forgiving; no engagement dark patterns; self-hosted simplicity (single binary, SQLite, local files); accessible beauty (keyboard, contrast, screen-reader basics). One polished light theme only (no dark mode).

### D. Personas
Site Owner/Admin; Album Owner (owner-only vs community mode); Invited Viewer; Public Visitor (may react if enabled; commenting requires signup, admin-gated).

### E. Functional detail

**Setup** at `/setup` when no admin: site name (default `Anatome`), admin name/email/password/slug, base URL (inferred, editable), `allow_user_albums` default false, `allow_public_searchable` default true. Email unique; slug unique/lowercase/3–40/`a-z0-9-`; password stored only as hash; `/setup` inaccessible after first admin.

**Auth**: email/password login, logout, session cookie, CSRF for mutating browser requests, password-reset token model exists (email send may be stubbed). Sessions: HttpOnly, Secure-when-HTTPS, SameSite=Lax, server-side table with expiry.

**Profiles**: `/a/{slug}`; reserved slugs blocked (`api admin assets albums popular login logout signup setup settings invite uploads healthz robots.txt favicon.ico`). Shows name, avatar placeholder, public-searchable albums.

**Invitations**: email invite (specific email, single-use default, album- or site-level); link invite (token in URL, `max_uses` + `expires_at` nullable). Flow: open `/invite/{token}` → validate → signup (name/email/password/slug; locked email prefilled+disabled) → grant access → land on album/home. Invalid/expired → friendly error; used single-use cannot reuse; slug validated pre+on submit; redemption transactional.

**Albums**: fields per data model; URL `/albums/{album_slug}`, slugs globally unique. Admin always creates; non-admin only if `allow_user_albums`. Wizard: Details→Visibility→Upload→Review; draft before publish. Visibility: `invite_only` (access list + owner/admin), `public_unlisted` (URL only, not in `/popular`/search), `public_searchable` (public, eligible for `/popular` + profile).

**Roles**: owner/manager/contributor/viewer in DB; UI may expose owner/viewer minimally. Users can't upload to others' albums unless added as contributor.

**Image reprocessing (shared pipeline, both modes)**: a single `internal/media` package processes every added image identically whether uploaded via the browser (serve) or scanned from disk (static). Steps: decode → read capture-date + EXIF Orientation → apply orientation to pixels (rotate/flip upright) → re-encode all derivatives from the decoded, oriented pixels. Outputs carry **zero** metadata — EXIF, GPS, ICC profile, XMP, and comment segments are all dropped. Capture-date is retained only as a stored field for sorting; it never appears in output files. This guarantees clean, privacy-safe, correctly-oriented images regardless of source.

**Uploads**: JPEG/PNG/WebP/GIF; multi-file drag-drop with per-file progress; validate MIME by content sniffing + extension; configurable max size (20MB default); store original (private). Reprocessing pipeline generates WebP thumb≈480 / display≈1600 / large≈2560 for display. **Download/copy** uses a re-encoded, metadata-free image whose container matches the original type (PNG original → PNG; JPEG/WebP/GIF → JPEG; images with transparency → PNG), gated per-album by downloads-enabled in serve mode and always shipped as a `download/` derivative in static mode. Raw original bytes are never served or copied. Storage: `media/originals/{photo_id}.{ext}` (private, never served), `media/derived/{photo_id}/{thumb|display|large}.webp`, `media/derived/{photo_id}/download.{png|jpg}`.

**Gallery UI**: album hero (cover, title, description, owner, visibility badge, share); photo grid (masonry/quilted desktop, 2-col mobile; toggle Comfortable/Dense/Slideshow; `srcset`; lazy; blur/dominant-color placeholder; no CLS via stored dimensions). Lightbox: full-screen; prev/next; Esc closes; arrows navigate; mobile swipe; comments panel; reaction row; caption/metadata; share-photo link when public.

**Comments**: targets album/photo; top-level `parent_comment_id NULL`, replies set it; UI shows one nested level (DB allows deeper); optional sanitized markdown-lite; edit/delete own; admin/owner delete any in accessible album.

**Reactions**: targets album/photo (comment optional); types `like love laugh wow sad angry`; one per user per target; change/remove; aggregate counts.

**`/popular`**: public-searchable only, decaying score:
```text
engagement = views*0.10 + reactions*1.00 + comments*2.00 + replies*1.25
           + distinct_engaged_users*2.50 + recent_uploads*0.75
age_hours = max(1, hours_since(last_meaningful_activity_at))
score = engagement / pow(age_hours + 2, 1.35)
```
Dedup anon views by privacy-preserving session hash; ignore repeat refresh <6h; don't count owner views; cap view contribution; exclude unlisted/invite-only. Windows today/week/month/all. Cards show cover/title/owner/photo_count/reaction_count/comment_count/relative last activity. Disabling discovery hides route (404). Public-searchable albums also feed `/sitemap.xml` and allow indexing.

**Admin settings**: site profile (name, base URL, logo); permissions (`allow_user_albums`); discovery (`/popular`, public-searchable); invites (allow link invites, default expiry/max-uses); uploads (max size, formats); privacy (EXIF, indexing). No SMTP UI — email config via environment/CLI only.

**Notifications/Activity**: in-app activity page; notify on comments/replies/reactions to owned/participated content; email optional.

**Search**: public-searchable albums + my accessible albums by title/description; FTS5 if available else `LIKE`.

### F. Information architecture
Public: `/ /login /signup /invite/{token} /popular /albums/{slug} /albums/{slug}/photos/{photo_id} /a/{slug} /setup /healthz`.
Signed-in: `/home /albums/new /albums/{slug}/edit /settings/profile /settings/admin /activity`.
API: `/api/v1/{session,setup,users/me,users/{id},slug-check,invites,invites/{token},albums,albums/{id},albums/{id}/access,albums/{id}/photos,photos/{id},comments,comments/{id},reactions,popular,activity,admin/settings}`. JSON; error shape `{"error":{"code","message","fields?}}`; proper status codes; mutating endpoints require auth + CSRF.

### G. Data model
Text IDs generated in Go (opaque, prefixed). Tables: `users, sessions, settings, invites, albums, album_access, photos, comments, reactions, album_events` (schema as previously specified; `album_events` powers popularity + activity). Recommended indexes:
```sql
idx_albums_visibility_status(albums: visibility,status,deleted_at)
idx_photos_album_order(photos: album_id,sort_order,deleted_at)
idx_comments_album_created(comments: album_id,created_at,deleted_at)
idx_reactions_target(reactions: target_type,target_id)
idx_album_events_album_created(album_events: album_id,created_at)
idx_album_events_type_created(album_events: event_type,created_at)
idx_invites_token_hash(invites: token_hash)
idx_sessions_token_hash(sessions: token_hash)
```

### H. Technical architecture
Backend: Go; `gorilla/mux`; `modernc.org/sqlite` (serve only); `net/http` with read/write/idle timeouts; React assets embedded via `go:embed`; static generator writes HTML/CSS/JS + WebP derivatives without HTTP/SQLite; media path via CLI flag; SQL migrations embedded, applied on serve startup only. Frontend: React + Vite + TS; React Router; `fetch` wrapper; explicit design tokens; shared gallery components reusable by static gen (static may render via Go templates using the same CSS + a small JS lightbox bundle). CLI: explicit `serve`/`static` subcommands; legacy `anatome --addr` may alias to `serve` only.

### I. Security & privacy
Enforce visibility on all media routes; never log raw invite tokens (IDs/hashes only); store invite/session tokens as hashes; bcrypt/Argon2id passwords; validate uploads by sniffing; sanitize user HTML/markdown; CSRF for cookie-auth mutations; rate-limit login/signup/invite/comments; exclude private engagement from discovery; robots policy per setting; **every served/generated image is fully re-encoded with all metadata (EXIF/GPS/ICC/XMP/comments) dropped and orientation baked into pixels — no source metadata ever reaches a client**.

### J. Performance
Album first meaningful content <2s for 50-photo album; lazy-load grid; never load originals as thumbnails; synchronous derivative generation acceptable in v1 with progress UI; index common queries; `/popular` computed on request with indexed events.

### K. UI direction
Premium editorial: warm off-white background, large photo surfaces, minimal chrome, rounded-but-restrained cards, subtle shadows/hairlines, clear type hierarchy, soft lightbox/hover transitions. Screens: landing, home dashboard, album page, lightbox, invite signup (slug preview), popular. Empty states for no-albums / no-shared / no-popular / no-comments.

### L. Resolved open questions
Static photo detail pages optional (album + lightbox sufficient for v1). Static cover = first photo, shown with title + owner. Static recurses subfolders by default. Public visitors may react (if enabled) but cannot comment without signup (admin-gated). Email invites as copyable links (mailto acceptable). Album URLs globally unique `/albums/{slug}`. **Downloads/copy-to-clipboard return a re-encoded, fully metadata-free image matching the original's type (PNG/JPEG); raw original bytes are never served. All images in both modes go through one shared reprocessing pipeline that auto-applies EXIF orientation to pixels and drops every metadata block (EXIF/GPS/ICC/XMP/comments). Display images are WebP. Static mode ships a `download/` derivative and exposes a download/copy control; serve mode gates downloads per-album.** Single polished theme (no dark mode). Public-searchable albums feed `/sitemap.xml` + indexing. Email config via env/CLI only (no SMTP UI). Owners may caption every album and photo.

---

## Progress

- [x] Phase 1 — CLI skeleton, serve boot, `/healthz`, embedded SPA, Taskfile
- [x] Phase 2 — Static generation MVP (manifest, derivatives, no-API output)
- [x] Phase 3 — First-run setup, session auth, slug validation, CSRF
- [ ] Phase 4 — Shared `internal/media` reprocessing pipeline (auto-orient + drop all metadata) + Albums & uploads (CRUD, WebP derivatives, protected media, access checks)
- [ ] Phase 5 — Invites & signup (email + link invites, transactional redemption)
- [ ] Phase 6 — Comments & reactions (threaded replies, moderation, aggregate counts)
- [ ] Phase 7 — Popular, profiles, activity, search & visual polish
- [ ] Phase 8 — React frontend build (all routes, premium gallery/lightbox, static↔dynamic visual parity)
- [ ] Phase 9 — Convert static-gen display derivatives to WebP, add EXIF-stripped PNG/JPEG download derivative + download/copy control, align output layout/manifest with spec
- [ ] Phase 10 — Final verification pass (Verify command green; vet/fmt/tests clean)

### Next step
Implement **Phase 4**: build the shared `internal/media` reprocessing pipeline (decode → read capture-date + orientation → auto-rotate pixels → re-encode WebP thumb/display/large and PNG/JPEG download derivative, dropping all metadata) and reuse it from both static gen and upload; add album + photo store accessors; album CRUD handlers with visibility-based access checks; multi-file upload with MIME sniffing and pipeline-driven derivative generation; protected media route enforcing visibility; tests for creation, access control, upload, and a metadata-free/correctly-oriented derivative assertion.
