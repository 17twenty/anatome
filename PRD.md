# PRD: Anatome Self-Hosted Photo Sharing

**Product name:** Anatome  
**Production domain:** `anatome.curiola.com`  
**Primary stack:** Go, Gorilla Mux, React, SQLite via `gitlab.com/cznic/sqlite`, single deployable binary with explicit `serve` and `static` operating modes  
**Document status:** Draft v1 for automated development loop  
**Target release:** v1 self-hosted private/public photo album site

---

## 1. Product Summary

Anatome is a self-hosted photo sharing system with two clearly separate modes:

1. **Dynamic serving mode:** a long-running web application for beautiful, private-by-default albums with lightweight social interaction: comments, threaded replies, reactions, invitations, public sharing links, and an optional community mode where invited users can create and share their own albums.
2. **Static generation mode:** a Hugo-like command that turns a folder of photos into static HTML/CSS/JS album pages, writing to an output directory such as `./dist`, without SQLite, authentication, invites, comments, reactions, social sharing, or any long-running process.

Both modes should produce the same premium visual album experience. Static output should look like a read-only public album from the dynamic site, but it must not imply any interactive or account-backed features.

The product should feel closer to a polished private family/community gallery than an ad-driven social network. It should keep the best parts of Flickr, Facebook photo albums, and MeWe-style private communities while avoiding common frustrations: confusing privacy, noisy algorithmic feeds, cluttered album pages, weak photo organization, and slow browsing.

### Core promise

> Create a beautiful album in minutes. Run it as a private social photo site when interaction matters, or generate a static gallery when all you need is fast, beautiful, database-free publishing.

---

## 2. Operating Modes

Anatome v1 must make the distinction between **serving a dynamic site** and **generating static output** obvious in the CLI, documentation, code structure, and implementation milestones.

### 2.1 Mode A: Dynamic serving mode

Dynamic mode is the long-running application server.

Example command:

```bash
anatome serve   --addr=":8080"   --db="./data/anatome.sqlite"   --media="./data/media"   --base-url="https://anatome.curiola.com"
```

Dynamic mode responsibilities:

- Starts an HTTP server and remains running until stopped.
- Opens or creates the SQLite database.
- Runs embedded migrations.
- Ensures media directories exist.
- Serves the embedded React application.
- Serves API routes under `/api/v1/*`.
- Enforces authentication, album visibility, invitations, comments, reactions, access lists, admin settings, and `/popular`.
- Stores originals and generated derivatives under the configured media path.

Dynamic mode must be the implementation path for the social/private product described in the rest of this PRD.

### 2.2 Mode B: Static generation mode

Static mode is a one-shot generator, not a server.

Example command:

```bash
anatome static   --album="Meyer Family Weekend"   --date="2026-01-01"   --path="/path/to/album"   --output-path="./dist"
```

Static mode responsibilities:

- Reads source photos from `--path`.
- Generates a static album into `--output-path`.
- Produces HTML, CSS, JavaScript, thumbnails, display-sized images, album metadata, and a static landing/index page.
- Can be run repeatedly against the same `--output-path` to add or update static albums without using SQLite.
- Maintains a static manifest file inside the output directory, for example `anatome-static-manifest.json`, to track generated albums, slugs, source metadata, dates, and output paths.
- Produces the same visual design language as dynamic album pages.
- Does not start a web server.
- Does not create, read, or require SQLite.
- Does not support login, signup, comments, replies, reactions, invitations, `/popular`, private access control, admin settings, notifications, uploads through the browser, or protected media routes.

Static mode output must be deployable to any static host. It should also work locally by opening the generated files where practical, though using a basic static file server for local preview is acceptable if browser security restrictions require it.

### 2.3 Mode comparison

| Capability | `anatome static` | `anatome serve` |
|---|---:|---:|
| Long-running HTTP server | No | Yes |
| SQLite database | No | Yes |
| Output directory | Yes, via `--output-path` | No, except embedded frontend/media storage |
| Add more albums over time | Yes, by re-running against the same output path | Yes, through the web app |
| Album visual design | Yes | Yes |
| Static landing/index page | Yes | Served by app |
| Authentication and users | No | Yes |
| Invite links/email invites | No | Yes |
| Private/invite-only albums | No | Yes |
| Comments, threads, reactions | No | Yes |
| `/popular` | No | Yes |
| Browser uploads | No | Yes |
| Local filesystem media store | Generated derivatives in output path | Originals and derivatives in media path |

### 2.4 Shared design contract

Static and dynamic album pages should share frontend components and design tokens wherever practical so that a static album and a dynamic public album are visually indistinguishable at first glance. Differences should be capability-based: static pages hide unavailable interactive controls rather than showing disabled social UI.

---

## 3. Goals and Non-Goals

### 2.1 Goals

1. Allow the site owner to create, manage, and share albums.
2. Allow other users to create albums only when site-level settings permit it.
3. Support public albums shareable by URL.
4. Support invite-only albums with access controlled by maintained user membership.
5. Support invite via reusable link or individual email invitation.
6. Provide signup flow from invite links with name, email, and custom profile URL.
7. Provide album comments, threaded replies, and reactions.
8. Provide a visually exceptional photo browsing experience: responsive grid, lightbox, keyboard navigation, mobile-friendly gestures, and fast thumbnails.
9. Provide `/popular` for public albums using an internal time-decayed popularity algorithm.
10. Provide a `serve` command for the long-running dynamic site.
11. Provide a `static` command for database-free album generation into an `--output-path`.
12. Allow repeated static generation into the same output path to add/update static albums without requiring a database.
13. Ship as a single Go binary containing the built React frontend and static-generation templates/assets.
14. Store dynamic-mode app data in SQLite next to the binary by default, with override via CLI parameter.
15. Use Taskfile (`taskfile.dev`) for repeatable dev/build/test workflows.

### 2.2 Non-Goals for v1

1. Native mobile apps.
2. Federation, ActivityPub, or external social posting.
3. Full Facebook-style news feed.
4. Facial recognition.
5. AI tagging or AI edits.
6. Payment/subscription features.
7. Multi-tenant SaaS hosting.
8. Video transcoding beyond optional raw file attachment support.
9. End-to-end encryption.
10. External object storage as a primary requirement. Local filesystem storage is the v1 default.

---

## 4. Product Principles

1. **Private by default:** Creating an album should start invite-only unless the owner chooses public.
2. **Clear sharing state:** Every album page must clearly show who can see it and how it is shared.
3. **Photo-first UI:** Images should dominate the interface; controls should appear contextually without clutter.
4. **Fast and forgiving:** Uploads, reordering, edits, and permission changes should be resilient and easy to undo where practical.
5. **No engagement dark patterns:** Popularity exists for public discovery only, not for manipulating private albums.
6. **Self-hosted simplicity:** Single binary, SQLite, local files, predictable backups.
7. **Accessible beauty:** The UI should look premium while meeting keyboard, contrast, and screen-reader basics.

---

## 5. Research and Design Inspiration

### 5.1 What to borrow

**From Flickr-like galleries**

- Strong photo organization with albums/sets.
- Public/private controls.
- Shareable guest access concepts.
- Photo detail pages with metadata, comments, favorites/reactions.
- Browsing layouts such as justified, slideshow, and detail views.

**From Facebook photo albums**

- Familiar social affordances: comments, replies, reactions, notifications.
- Easy sharing to a known audience.
- Activity can revive older photos when a conversation happens.

**From MeWe-style private communities**

- Privacy-forward positioning.
- No ads, no tracking-based manipulation.
- Community/group sharing model.
- User control over experience rather than opaque algorithmic feeds.

**From modern gallery UI patterns**

- Masonry and quilted layouts for visual interest and efficient use of mixed aspect ratios.
- Uniform grid option for fast scanning.
- Large hero/cover moment for albums.
- Full-screen lightbox with comments side panel.
- Mobile-first browsing with generous tap targets and sticky bottom actions.

### 5.2 What to improve

1. **Privacy clarity:** Do not bury album visibility behind multiple menus. Show a persistent visibility badge: `Private`, `Invite only`, `Public link`, or `Public searchable`.
2. **Album ownership:** Make it obvious who owns an album and who can contribute.
3. **Less feed noise:** No infinite mixed feed for v1. Use purposeful pages: Home, Albums, Popular, Activity, Settings.
4. **Better discussion context:** Comments should attach to either an album or a specific photo. Photo comments should be visible in lightbox without losing place in the album.
5. **Better public discovery:** `/popular` should be transparent and based on recent meaningful engagement, not black-box recommendations.
6. **Simple custom URLs:** Invite-link signup asks for custom profile URL early, but validates availability and safe characters immediately.
7. **Fast perceived performance:** Generate thumbnails and blur placeholders. Never load original images in the grid.

---

## 6. Personas

### 6.1 Site Owner / Admin

The person running `anatome.curiola.com`. They manage global settings, invitations, users, public visibility, storage, and moderation.

### 6.2 Album Owner

A user allowed to create albums. In owner-only mode, this is only the site owner. In community mode, other users can create albums too.

### 6.3 Invited Viewer

A user invited by email or invite link. They can view albums they have access to, comment, react, and optionally create albums depending on permissions.

### 6.4 Public Visitor

An unauthenticated visitor with a public album link or browsing `/popular`. They can view public searchable albums. Commenting/reacting requires signup unless the site owner enables guest interactions later.

---

## 7. Key User Stories

### 7.1 Admin and setup

- As a site owner, I can run one binary and have the SQLite database and media folders created automatically.
- As a site owner, I can specify the SQLite path and media path using CLI flags.
- As a site owner, I can create the first admin account during initial setup.
- As a site owner, I can decide whether regular users are allowed to create albums.
- As a site owner, I can disable public searchability globally.

### 7.2 Invitations and signup

- As an admin or album owner, I can invite people by email.
- As an admin or album owner, I can create an invite link for an album.
- As an invited user, opening an invite link takes me to signup if I do not have an account.
- As an invited user, signup requires name, email, password, and custom profile URL.
- As a user, my profile URL is available at `https://anatome.curiola.com/{slug}`.
- As a user, I get a clear error if my desired slug is unavailable or invalid.

### 7.3 Albums

- As an album owner, I can create an album with title, description, cover photo, visibility, and contribution settings.
- As an album owner, I can upload multiple photos at once.
- As an album owner, I can reorder photos by drag and drop.
- As an album owner, I can edit photo title, description, alt text, capture date, and location text.
- As an album owner, I can set album visibility to invite-only, public unlisted link, or public searchable.
- As an album owner, I can invite users, remove users, and change their role for the album.
- As an album owner, I can delete an album after confirmation.

### 7.4 Viewing

- As a viewer, I can open an album and browse a beautiful responsive photo grid.
- As a viewer, I can open a photo in a lightbox.
- As a viewer, I can navigate photos with keyboard arrows, swipe, or on-screen controls.
- As a viewer, I can see photo captions and comments in the lightbox.
- As a viewer, I can download original images only when the album owner allows downloads.

### 7.5 Social interaction

- As a signed-in viewer, I can react to an album or photo.
- As a signed-in viewer, I can comment on an album or photo.
- As a signed-in viewer, I can reply to comments in a thread.
- As a comment author, I can edit or delete my own comment within moderation rules.
- As an album owner or admin, I can delete inappropriate comments.

### 7.6 Public discovery

- As a public visitor, I can browse `/popular` for public searchable albums.
- As a public visitor, I can sort/filter popular albums by time window: today, week, month, all.
- As a public visitor, I can open public searchable album pages.
- As a site owner, I can turn off `/popular` entirely.

### 7.7 Static generation

- As a site owner, I can generate a beautiful static album from a folder of photos without starting a server.
- As a site owner, I can choose the source folder using `--path`.
- As a site owner, I can set the album title using `--album`.
- As a site owner, I can set the album date using `--date`.
- As a site owner, I can choose the generated site directory using `--output-path`.
- As a site owner, I can run the static command again with a different album and the same `--output-path` to add another album to the generated static site.
- As a static-site visitor, I can browse generated albums with the same polished gallery and lightbox visual treatment as the dynamic site.
- As a static-site visitor, I do not see login, signup, comments, reactions, invite, private sharing, or `/popular` UI.

---

## 8. Functional Requirements

### 8.1 Initial setup

On first run, if no admin exists, the app shows setup at `/setup`.

Setup fields:

- Site name, default `Anatome`.
- Admin name.
- Admin email.
- Admin password.
- Admin profile slug.
- Base URL, default inferred from request host but editable.
- Allow user-created albums: default `false`.
- Allow public searchable albums: default `true`.

Acceptance criteria:

- `/setup` is inaccessible after first admin creation.
- Admin email must be unique.
- Slug must be unique, lowercase, 3-40 characters, `a-z`, `0-9`, hyphen only.
- Password is stored only as a secure password hash.

### 8.2 Authentication

Required:

- Email/password login.
- Logout.
- Session cookie auth.
- CSRF protection for mutating browser requests.
- Password reset token flow can be stubbed in v1 if email provider is not configured, but token model must exist.

Session requirements:

- HTTP-only cookies.
- Secure cookies when base URL is HTTPS.
- SameSite=Lax.
- Server-side session table with expiry.

### 8.3 User profile URLs

Profile path pattern:

- `/a/{slug}` for user profiles.
- Reserved slugs must be blocked: `api`, `admin`, `assets`, `albums`, `popular`, `login`, `logout`, `signup`, `setup`, `settings`, `invite`, `uploads`, `healthz`, `robots.txt`, `favicon.ico`.

Profile displays:

- Name.
- Avatar placeholder or uploaded avatar.
- Public searchable albums owned by that user.
- Optional bio in later release; include nullable column now only if useful.

### 8.4 Invitations

Invite types:

1. **Email invitation**
   - Created for a specific email.
   - Can grant access to one album, or site-level signup access.
   - Token is single-use by default.

2. **Link invitation**
   - Token embedded in URL.
   - May be single-use, limited-use, or unlimited until expiry.
   - In v1, support `max_uses` nullable and `expires_at` nullable.

Invite signup flow:

1. User opens `/invite/{token}`.
2. Backend validates token.
3. If signed out, frontend shows signup form.
4. Signup asks for name, email, password, custom profile slug.
5. If email invite has a locked email, email field is pre-filled and disabled.
6. After signup, user is granted intended album/site access.
7. User lands on invited album or home.

Acceptance criteria:

- Invalid/expired invite shows a friendly error page.
- Used single-use token cannot be reused.
- Slug availability validates before submit and on submit.
- Invite redemption is transactional.

### 8.5 Albums

Album fields:

- ID.
- Owner user ID.
- Slug.
- Title.
- Description.
- Cover photo ID.
- Visibility: `invite_only`, `public_unlisted`, `public_searchable`.
- Comments enabled: boolean.
- Reactions enabled: boolean.
- Downloads enabled: boolean.
- Contributions enabled: boolean.
- Created at, updated at, published at.
- Deleted at nullable.

Album URL:

- Preferred: `/albums/{album_slug}`.
- Album slugs must be unique globally for v1.
- Later option: `/{user_slug}/{album_slug}` if namespace collisions become desirable.

Album creation requirements:

- Admin can always create albums.
- Non-admin users can create albums only if global setting `allow_user_albums = true`.
- Album creation wizard steps: Details, Visibility, Upload, Review.
- User can save album as draft before publishing.

Visibility behavior:

- `invite_only`: visible only to users in album access list plus owner/admin.
- `public_unlisted`: visible to anyone with URL, not shown on `/popular`, not indexed in internal search.
- `public_searchable`: visible to anyone, eligible for `/popular` and owner public profile.

### 8.6 Album access roles

Roles:

- `owner`: full control.
- `manager`: edit album details, upload photos, moderate comments, invite people.
- `contributor`: upload photos if contributions enabled.
- `viewer`: view, comment, react.

For v1, UI can expose only owner/viewer unless implementing manager/contributor is low effort. Database should support roles now.

### 8.7 Photo upload and storage

Supported formats for v1:

- JPEG.
- PNG.
- WebP.
- GIF.

Upload requirements:

- Multi-file drag-and-drop upload.
- Upload progress per file.
- Server validates MIME and file extension.
- Server enforces configurable max upload size.
- Store original file on local filesystem.
- Generate at least three derivatives:
  - Thumb: approx 480px longest edge.
  - Display: approx 1600px longest edge.
  - Large: approx 2560px longest edge.
- Preserve original for download when enabled.
- Strip or retain EXIF based on site setting; default strip GPS from public derivatives.
- Maximum filesize configured site-wide, 20MB by default.

Storage layout:

```text
./data/
  anatome.sqlite
  media/
    originals/{photo_id}.{ext}
    derived/{photo_id}/thumb.webp
    derived/{photo_id}/display.webp
    derived/{photo_id}/large.webp
```

CLI flags:

```text
--addr :8080
--db ./data/anatome.sqlite
--media ./data/media
--base-url https://anatome.curiola.com
--dev false
```

### 8.8 Static generation

Static generation is a first-class v1 feature and must not be implemented as an afterthought or as a dynamic-site export requiring SQLite.

Command shape:

```bash
anatome static   --album="Name of Album"   --date="2026-01-01"   --path="/path/to/album"   --output-path="./dist"
```

Required flags:

- `--album`: human-readable album title.
- `--date`: album date in `YYYY-MM-DD` format.
- `--path`: source folder containing photos.
- `--output-path`: generated static site directory.

Optional flags:

- `--slug`: override generated album slug. If omitted, derive from `--album`.
- `--description`: album description.
- `--force`: overwrite an existing album with the same slug in the output path.
- `--clean`: remove orphaned generated files for the target album before regenerating it.
- `--base-path`: path prefix for deployments under a subdirectory, default `/`.

Static source behavior:

- Recursively scan `--path` for supported image files unless `--recursive=false` is added later.
- Sort photos by EXIF capture date when available, then filename.
- Generate stable photo IDs from content hash or source-relative path hash.
- Generate thumbnails and display-sized derivatives inside `--output-path`.
- Strip EXIF/GPS from generated derivatives.
- Never copy originals unless a future explicit `--copy-originals` flag is added.

Static output layout:

```text
./dist/
  index.html
  albums/
    meyer-family-weekend/
      index.html
      photos/
        photo-id.html              # optional if direct photo pages are generated
  assets/
    anatome.css
    anatome.js
  media/
    meyer-family-weekend/
      thumb/{photo_id}.webp
      display/{photo_id}.webp
      large/{photo_id}.webp
  anatome-static-manifest.json
```

Static manifest requirements:

```json
{
  "generator": "anatome",
  "version": 1,
  "albums": [
    {
      "slug": "meyer-family-weekend",
      "title": "Meyer Family Weekend",
      "date": "2026-01-01",
      "description": "",
      "source_path_fingerprint": "...",
      "photo_count": 42,
      "generated_at": "2026-06-08T00:00:00Z"
    }
  ]
}
```

Static generation acceptance criteria:

- Running `anatome static --album="A" --date="2026-01-01" --path="./album-a" --output-path="./dist"` creates a browsable static site in `./dist`.
- Running the command again with album `B` and the same `--output-path` adds album `B` without removing album `A`.
- Running the command again with the same album slug fails safely unless `--force` is provided.
- Generated static pages contain no calls to `/api/v1/*`.
- Generated static pages do not require SQLite or any server-side runtime.
- Generated static pages do not show auth, invites, comments, reactions, `/popular`, admin settings, or private visibility controls.
- Generated album pages use the same gallery layout, typography, responsive image behavior, and lightbox styling as dynamic public album pages.

### 8.9 Gallery UI

Album page sections:

1. Album hero with cover image, title, description, owner, visibility badge, share button.
2. Photo grid.
3. Album-level comments.

Grid requirements:

- Default desktop: masonry or quilted layout.
- Default mobile: 2-column masonry or adaptive grid.
- Provide layout toggle: Comfortable, Dense, Slideshow.
- Use responsive image `srcset`.
- Use lazy loading.
- Show dominant-color or blur placeholder.
- Avoid cumulative layout shift by storing image dimensions.

Lightbox style requirements:

- Full-screen overlay.
- Previous/next controls.
- Keyboard support: Esc closes; arrows navigate.
- Mobile swipe navigation.
- Right-side or bottom comments panel depending on viewport.
- Reaction control.
- Caption/metadata display.
- Share photo link if album permits public access.

### 8.10 Comments and threads

Comment target types:

- Album.
- Photo.

Threading model:

- Top-level comments have `parent_comment_id = NULL`.
- Replies use `parent_comment_id`.
- should support one visible nested level in UI. Database may allow arbitrary nesting, but UI should flatten deeper replies.

Comment features:

- Markdown-lite formatting optional. If included, sanitize output.
- Mentions not required in v1.
- Edit own comment.
- Delete own comment.
- Admin/owner delete any comment in accessible album.

### 8.11 Reactions

Reaction targets:

- Album.
- Photo.
- Comment optional; defer unless cheap.

Reaction types for v1:

- `like`.
- `love`.
- `laugh`.
- `wow`.
- `sad`.
- `angry`.

Rules:

- One reaction per user per target.
- User can change reaction.
- User can remove reaction.
- Aggregate counts shown.

### 8.12 `/popular` discovery

`/popular` shows public searchable albums ranked by a decaying popularity score.

Inputs:

- Unique views.
- Reactions.
- Comments.
- Comment replies.
- Recent uploads or album updates.
- Age of album or latest meaningful activity.

Recommended scoring formula:

```text
engagement_score =
  (unique_view_count * 0.10) +
  (reaction_count * 1.00) +
  (comment_count * 2.00) +
  (reply_count * 1.25) +
  (distinct_engaged_users * 2.50) +
  (recent_photo_upload_count * 0.75)

age_hours = max(1, hours_since(last_meaningful_activity_at))

decay = pow((age_hours + 2), 1.35)

popular_score = engagement_score / decay
```

Definitions:

- `unique_view_count`: count of unique signed-in users plus approximate anonymous sessions in selected time window.
- `distinct_engaged_users`: users who reacted or commented in selected time window.
- `last_meaningful_activity_at`: max of album publish time, latest photo upload, latest comment, latest reaction.
- Anonymous views should be de-duplicated by privacy-preserving session hash where possible.

Anti-abuse rules:

- Do not count repeated refreshes from same session within 6 hours.
- Do not count owner views toward popularity.
- Cap view contribution so views alone cannot dominate comments/reactions.
- Public unlisted albums are excluded.
- Invite-only albums are excluded.

Time windows:

- Today: activity in last 24 hours.
- Week: activity in last 7 days.
- Month: activity in last 30 days.
- All: activity all time, still decayed by latest activity.

Acceptance criteria:

- `/popular` loads for signed-out users when enabled.
- Each album card shows cover, title, owner, photo count, reaction count, comment count, and relative last activity time.
- Disabling public discovery hides route or returns 404.

### 8.13 Admin settings

Admin settings sections:

- Site profile: name, base URL, logo optional.
- User permissions: allow user-created albums.
- Public discovery: enable `/popular`, allow public searchable albums.
- Invites: allow link invites, default expiry, default max uses.
- Uploads: max file size, allowed formats.
- Privacy: EXIF handling, public indexing.
- Email: SMTP settings for invitations and password reset.

### 8.14 Notifications

v1 minimum:

- In-app activity page for current user.
- Notify user of comments/replies on albums/photos they own or commented on.
- Email notifications optional depending on SMTP configuration.

Activity item examples:

- `Mia reacted to your photo`.
- `Sam commented on Beach Weekend`.
- `Alex replied to your comment`.

### 8.15 Search

v1 internal search:

- Search public searchable albums by title/description.
- Search my accessible albums when signed in.
- Use SQLite FTS5 if available in chosen driver; otherwise implement simple `LIKE` search and leave FTS as enhancement.

---

## 9. Information Architecture

### Public routes

```text
/                         Landing or signed-in home
/login                    Login
/signup                   Signup only when invite token allows or public signup enabled later
/invite/{token}           Invite landing/signup
/popular                  Popular public albums
/albums/{album_slug}      Album page
/albums/{album_slug}/photos/{photo_id}  Direct photo lightbox route
/a/{user_slug}            User profile
/setup                    First-run setup only
/healthz                  Health check
```

### Signed-in routes

```text
/home                     User dashboard
/albums/new               Create album
/albums/{album_slug}/edit Edit album
/settings/profile         Profile settings
/settings/admin           Admin settings
/activity                 Notifications/activity
```

### API routes

```text
/api/v1/session
/api/v1/setup
/api/v1/users/me
/api/v1/users/{id}
/api/v1/slug-check?slug=
/api/v1/invites
/api/v1/invites/{token}
/api/v1/albums
/api/v1/albums/{id}
/api/v1/albums/{id}/access
/api/v1/albums/{id}/photos
/api/v1/photos/{id}
/api/v1/comments
/api/v1/comments/{id}
/api/v1/reactions
/api/v1/popular
/api/v1/activity
/api/v1/admin/settings
```

---

## 10. Technical Architecture

### 10.1 Backend

- Language: Go.
- Router: `github.com/gorilla/mux` for dynamic serving mode.
- Database: SQLite via `gitlab.com/cznic/sqlite` in dynamic mode only.
- HTTP server: standard `net/http` with explicit read/write/idle timeouts in dynamic mode only.
- Static frontend: built React assets embedded into Go binary with `embed` for dynamic mode.
- Static generator: Go-based renderer that writes static HTML/CSS/JS and image derivatives to `--output-path` without starting HTTP or opening SQLite.
- Local media: filesystem path configurable by CLI flag in dynamic mode.
- Migrations: SQL migrations embedded into binary and applied on dynamic startup only.

### 10.2 Frontend

- React for the dynamic web application.
- Build with Vite unless another bundler is chosen.
- TypeScript recommended.
- React Router for SPA routing in dynamic mode.
- Data fetching via `fetch` wrapper; no heavy client state framework required for v1.
- CSS approach: Tailwind CSS or CSS Modules. Choose one and keep design tokens explicit.
- Shared design tokens and gallery components should be reusable by static generation where practical.
- Static mode may render HTML from Go templates using the same CSS and a small static JavaScript lightbox bundle, instead of shipping the full dynamic React app.

### 10.3 CLI model

The binary must expose explicit subcommands so operators cannot confuse dynamic serving with static generation.

```text
anatome serve [serve flags]
anatome static [static flags]
```

`anatome serve` flags:

```text
--addr :8080
--db ./data/anatome.sqlite
--media ./data/media
--base-url https://anatome.curiola.com
--dev false
```

`anatome static` flags:

```text
--album "Name of Album"
--date 2026-01-01
--path /path/to/album
--output-path ./dist
--slug optional-custom-slug
--description "Optional description"
--force false
--clean false
--base-path /
```

The legacy shape `anatome --addr ...` should not be the primary documented path. If implemented for convenience, it should alias to `anatome serve` only.

### 10.4 Dynamic serving model

`anatome serve` responsibilities:

1. Start HTTP server.
2. Open/create SQLite database.
3. Run migrations.
4. Ensure media directories exist.
5. Serve API under `/api/v1/*`.
6. Serve media under protected routes that enforce access.
7. Serve embedded React app for non-API routes.

Do not serve originals directly from static filesystem without auth checks.

### 10.5 Suggested repository layout

```text
.
├── Taskfile.yml
├── go.mod
├── cmd/anatome/main.go
├── internal/
│   ├── auth/
│   ├── config/
│   ├── db/
│   ├── httpserver/
│   ├── invite/
│   ├── album/
│   ├── photo/
│   ├── comment/
│   ├── reaction/
│   ├── popular/
│   ├── media/
│   ├── staticgen/
│   └── migrations/
├── web/
│   ├── package.json
│   ├── vite.config.ts
│   └── src/
├── embedded/
│   └── dist/          # generated, embedded by Go for dynamic serve mode
├── static-assets/     # static generator templates/assets, if kept separate
└── data/              # local dev only, gitignored
```

---

## 11. Data Model

Use UUID or ULID-style string IDs. If using SQLite integer IDs, expose opaque public IDs in API to avoid enumeration. For simplicity in v1, use text IDs generated in Go.

### 11.1 Tables

#### users

```sql
CREATE TABLE users (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  slug TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'user',
  avatar_photo_id TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
```

#### sessions

```sql
CREATE TABLE sessions (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id),
  token_hash TEXT NOT NULL UNIQUE,
  expires_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);
```

#### settings

```sql
CREATE TABLE settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
```

#### invites

```sql
CREATE TABLE invites (
  id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  created_by_user_id TEXT NOT NULL REFERENCES users(id),
  email TEXT,
  album_id TEXT,
  role TEXT NOT NULL DEFAULT 'viewer',
  max_uses INTEGER,
  used_count INTEGER NOT NULL DEFAULT 0,
  expires_at TEXT,
  created_at TEXT NOT NULL,
  revoked_at TEXT
);
```

#### albums

```sql
CREATE TABLE albums (
  id TEXT PRIMARY KEY,
  owner_user_id TEXT NOT NULL REFERENCES users(id),
  slug TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  cover_photo_id TEXT,
  visibility TEXT NOT NULL DEFAULT 'invite_only',
  comments_enabled INTEGER NOT NULL DEFAULT 1,
  reactions_enabled INTEGER NOT NULL DEFAULT 1,
  downloads_enabled INTEGER NOT NULL DEFAULT 0,
  contributions_enabled INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'draft',
  published_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
```

#### album_access

```sql
CREATE TABLE album_access (
  album_id TEXT NOT NULL REFERENCES albums(id),
  user_id TEXT NOT NULL REFERENCES users(id),
  role TEXT NOT NULL DEFAULT 'viewer',
  created_at TEXT NOT NULL,
  PRIMARY KEY (album_id, user_id)
);
```

#### photos

```sql
CREATE TABLE photos (
  id TEXT PRIMARY KEY,
  album_id TEXT NOT NULL REFERENCES albums(id),
  uploaded_by_user_id TEXT NOT NULL REFERENCES users(id),
  original_filename TEXT NOT NULL,
  storage_ext TEXT NOT NULL,
  mime_type TEXT NOT NULL,
  byte_size INTEGER NOT NULL,
  width INTEGER NOT NULL,
  height INTEGER NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  alt_text TEXT NOT NULL DEFAULT '',
  capture_date TEXT,
  location_text TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
```

#### comments

```sql
CREATE TABLE comments (
  id TEXT PRIMARY KEY,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  album_id TEXT NOT NULL REFERENCES albums(id),
  author_user_id TEXT NOT NULL REFERENCES users(id),
  parent_comment_id TEXT REFERENCES comments(id),
  body TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
```

#### reactions

```sql
CREATE TABLE reactions (
  id TEXT PRIMARY KEY,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  album_id TEXT NOT NULL REFERENCES albums(id),
  user_id TEXT NOT NULL REFERENCES users(id),
  reaction_type TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(target_type, target_id, user_id)
);
```

#### album_events

```sql
CREATE TABLE album_events (
  id TEXT PRIMARY KEY,
  album_id TEXT NOT NULL REFERENCES albums(id),
  actor_user_id TEXT REFERENCES users(id),
  event_type TEXT NOT NULL,
  weight REAL NOT NULL DEFAULT 0,
  anonymous_session_hash TEXT,
  created_at TEXT NOT NULL
);
```

Use `album_events` for popularity scoring and activity generation.

---

## 12. API Requirements

### 12.1 API conventions

- JSON request/response.
- Errors use consistent shape:

```json
{
  "error": {
    "code": "invalid_slug",
    "message": "That profile URL is already taken.",
    "fields": {
      "slug": "taken"
    }
  }
}
```

- Use proper HTTP status codes.
- Mutating endpoints require auth and CSRF token for cookie-auth browser calls.

### 12.2 Example endpoints

#### Check slug

```http
GET /api/v1/slug-check?slug=michealmeyer
```

Response:

```json
{
  "slug": "michealmeyer",
  "available": true
}
```

#### Create album

```http
POST /api/v1/albums
```

Request:

```json
{
  "title": "Meyer Family Weekend",
  "slug": "meyer-family-weekend",
  "description": "A weekend at the coast.",
  "visibility": "invite_only"
}
```

#### Popular albums

```http
GET /api/v1/popular?window=week
```

Response:

```json
{
  "items": [
    {
      "album_id": "alb_...",
      "slug": "coastal-weekend",
      "title": "Coastal Weekend",
      "owner": { "name": "Micheal Meyer", "slug": "michealmeyer" },
      "cover": { "thumb_url": "/api/v1/photos/ph_.../thumb" },
      "photo_count": 42,
      "reaction_count": 18,
      "comment_count": 7,
      "last_activity_at": "2026-06-08T10:00:00Z",
      "score": 4.82
    }
  ]
}
```

---

## 13. UI Direction

### 13.1 Visual style

Aim for a premium editorial gallery:

- Warm off-white or near-black background modes.
- Large photo surfaces.
- Minimal chrome.
- Rounded cards but not overly playful.
- Subtle shadows and hairline borders.
- Clear typography hierarchy.
- Soft transitions for lightbox and hover states.

### 13.2 Main screens

1. **Landing/signed-out home**
   - Site identity.
   - Short promise.
   - Login button.
   - Popular public albums if enabled.

2. **Home dashboard**
   - My albums.
   - Albums shared with me.
   - Create album CTA if allowed.
   - Recent activity.

3. **Album page**
   - Cover hero.
   - Privacy badge.
   - Share/invite button.
   - Masonry/quilted photo grid.
   - Album comments.

4. **Lightbox**
   - Edge-to-edge image area.
   - Comments panel.
   - Reaction row.
   - Metadata/caption.

5. **Invite signup**
   - Friendly album preview.
   - Signup form.
   - Slug preview: `anatome.curiola.com/{slug}`.

6. **Popular page**
   - Magazine-like album cards.
   - Time window filter.
   - Explain that only public searchable albums appear.

### 13.3 Empty states

- No albums: “Create your first album” with example cover treatment.
- No shared albums: “When someone invites you, albums will appear here.”
- No popular albums: “No public albums are trending yet.”
- No comments: “Start the conversation.”

---

## 14. Security and Privacy Requirements

1. All album/photo media routes must enforce visibility rules.
2. Never expose invite tokens in logs after initial receipt; log token IDs or hashes only.
3. Store invite/session tokens as hashes.
4. Hash passwords with Argon2id or bcrypt.
5. Validate uploaded files by content sniffing, not extension alone.
6. Sanitize user-generated HTML/Markdown.
7. Protect against CSRF for cookie-auth mutating requests.
8. Apply rate limits to login, signup, invite redemption, and comments.
9. Do not count private album engagement in public discovery.
10. Public/unlisted album pages should include appropriate `robots` policy based on site setting.
11. Strip GPS EXIF from derived public images by default.

---

## 15. Performance Requirements

- Album page first meaningful content under 2 seconds on typical broadband for 50-photo album.
- Grid must lazy-load images.
- Original images must not be loaded for thumbnails.
- Upload derivative generation can be synchronous in v1 for simplicity, but UI must show progress and final processing state.
- SQLite queries for common album pages should use indexes.
- `/popular` can be computed on request for v1 with indexed events; add materialized scores later if needed.

Recommended indexes:

```sql
CREATE INDEX idx_albums_visibility_status ON albums(visibility, status, deleted_at);
CREATE INDEX idx_photos_album_order ON photos(album_id, sort_order, deleted_at);
CREATE INDEX idx_comments_album_created ON comments(album_id, created_at, deleted_at);
CREATE INDEX idx_reactions_target ON reactions(target_type, target_id);
CREATE INDEX idx_album_events_album_created ON album_events(album_id, created_at);
CREATE INDEX idx_album_events_type_created ON album_events(event_type, created_at);
CREATE INDEX idx_invites_token_hash ON invites(token_hash);
CREATE INDEX idx_sessions_token_hash ON sessions(token_hash);
```

---

## 16. Taskfile Requirements

`Taskfile.yml` should include at least:

```yaml
version: '3'

tasks:
  dev:
    desc: Run backend and frontend in dev mode
    cmds:
      - task: dev:web
      - task: dev:server

  dev:web:
    dir: web
    cmds:
      - npm install
      - npm run dev

  dev:server:
    cmds:
      - go run ./cmd/anatome serve --dev --db ./data/anatome.sqlite --media ./data/media

  static:sample:
    desc: Generate a sample static album into ./dist-static
    cmds:
      - go run ./cmd/anatome static --album "Sample Album" --date "2026-01-01" --path ./testdata/sample-album --output-path ./dist-static --force

  test:
    cmds:
      - go test ./...
      - cd web && npm test -- --run

  build:web:
    dir: web
    cmds:
      - npm install
      - npm run build
      - rm -rf ../embedded/dist
      - mkdir -p ../embedded/dist
      - cp -R dist/* ../embedded/dist/

  build:
    deps: [build:web]
    cmds:
      - go build -o bin/anatome ./cmd/anatome

  clean:
    cmds:
      - rm -rf bin embedded/dist dist-static
```

Implementation may adjust commands, but task names must exist.

---

## 17. Milestones for Automated Development Loop

### Milestone 1: CLI skeleton, shared design shell, and dynamic boot ✅

- [x] Go module.
- [x] Explicit `serve` and `static` subcommands.
- [x] Gorilla Mux server for `serve`.
- [x] Config/CLI flags separated by mode.
- [x] SQLite connection using cznic driver in `serve` only (`modernc.org/sqlite`).
- [x] Embedded migrations for `serve` only.
- [x] Health check (`/healthz`).
- [x] React app placeholder served from embedded assets.
- [x] Taskfile dev/build/test.

Acceptance:

- [x] `task build` creates one binary.
- [x] `anatome serve --db ./data/anatome.sqlite --media ./data/media` starts with empty `./data`.
- [x] `/healthz` returns 200 in serve mode.
- [x] `anatome static --help` is present and does not attempt to open SQLite.

### Milestone 2: Static generation MVP ✅

- [x] Implement `anatome static`.
- [x] Read image folder from `--path` (recursive via `filepath.Walk`).
- [x] Generate derivatives (thumb 480px, display 1600px, large 2560px) into `--output-path`.
- [x] Generate `index.html`, album `index.html`, static assets (`anatome.css`, `anatome.js`), and `anatome-static-manifest.json`.
- [x] Re-running with the same output path can add a second album.
- [x] Static album visual treatment: masonry grid, lightbox, CSS design tokens matching dynamic shell.
- [x] Unit tests verifying acceptance criteria.

Acceptance:

- [x] `task static:sample` produces a browsable static site.
- [x] Static output contains no `/api/v1/*` calls.
- [x] Static generation works without SQLite.
- [x] Re-running with a different album adds it to the static index.

### Milestone 3: Setup and auth ✅

- [x] First-run setup.
- [x] User table.
- [x] Session auth.
- [x] Login/logout.
- [x] Slug validation.

Acceptance:

- [x] First admin can be created.
- [x] Setup route disabled afterward (returns 403 once an admin exists).
- [x] Login persists session.

### Milestone 4: Albums and uploads

- Create/edit/delete albums.
- Upload photos.
- Generate derivatives.
- Album grid page.
- Access checks.

Acceptance:

- Admin can create invite-only and public albums.
- Album page loads responsive grid.
- Private albums reject unauthorized access.

### Milestone 5: Invites and signup

- Email invite model.
- Link invite model.
- Invite signup flow.
- Album access list.

Acceptance:

- Link invite opens signup.
- Signup grants album access.
- Invalid/expired tokens fail safely.

### Milestone 6: Comments and reactions

- Album/photo comments.
- One-level threaded replies in UI.
- Reactions.
- Moderation delete.

Acceptance:

- Signed-in viewer can comment/react.
- Owner/admin can delete comments.
- Counts update correctly.

### Milestone 7: Popular and polish

- Album events.
- Decaying popularity score.
- `/popular` UI.
- Public profile pages.
- Visual polish and responsive QA.

Acceptance:

- Public searchable albums appear on `/popular`.
- Invite-only and public unlisted albums never appear.
- UI works well on desktop and mobile.

---

## 18. Open Questions

1. Static generation produce individual photo detail pages, or is album page + lightbox enough for v1?
2. Static mode simply uses the first photo by default presented with the title and author/owner information.
3. Should static mode recurse into subfolders by default, or only read the immediate `--path` directory?
4. Public visitors should be able to react but can't comment without signing up which is restricted by admins.
2. Email invites be generated as copyable links via mailto
3. Should album URLs be globally unique as `/albums/{slug}`, or owner-scoped as `/{user_slug}/{album_slug}`?
4. Users cannot upload to other users albums unless they're added as a contributor.
5. We never let users download originals, we always strip EXIF.
6. No darkmode, just one polished theme that isnt garish.
7. Public searchable albums allow search engine indexing and `/popular` discovery - this can be part of the server handler to /sitemap.xml 
8. No SMTP configuration - only environment/CLI configuration.
9. We allow album owners to title/provide a description or background info to every album and photo. i.e. "This is me and Chestnut about to jump into the leaves"

---

## 19. Source Notes Used for Product Direction

- Flickr’s public/private photo organization, albums/sets, comments, favorites, and guest-pass-style sharing inspired the album/access model.
- MeWe’s privacy-forward positioning, no targeting, and no newsfeed manipulation inspired the private/community direction.
- Current gallery UI references support masonry, quilted, and uniform gallery layouts, with image descriptions when useful.
- React Photo Album’s masonry/lightbox ecosystem is a possible implementation reference for the frontend gallery.
- Gorilla Mux supports path variables, method matching, subrouters, middleware, static files, and SPA serving patterns.
- `gitlab.com/cznic/sqlite` is the requested SQLite implementation for Go.

---

## Progress

### ✅ Done

**Milestone 1 — CLI skeleton, serve mode, dynamic boot** (iteration 1)
- `cmd/anatome/main.go`: explicit `serve` / `static` subcommand dispatch, no ambiguity.
- `internal/config`: separate `ParseServeFlags` / `ParseStaticFlags` so `static --help` never touches DB code.
- `internal/db`: SQLite open using `modernc.org/sqlite` (cznic driver), embedded SQL migrations in `internal/db/migrations/`, WAL mode, foreign keys enabled.
- `internal/httpserver`: Gorilla Mux server, `/healthz` returning `{"status":"ok"}`, graceful SIGTERM shutdown, embedded SPA handler serving `frontend/` dir. **Verified** via smoke test (healthz 200, SPA root HTML, db+media dirs auto-created).
- `Taskfile.yml`: all required tasks present (`dev`, `dev:web`, `dev:server`, `static:sample`, `test`, `build:web`, `build`, `build:fast`, `clean`).
- `go.mod`: `gorilla/mux v1.8.1`, `modernc.org/sqlite v1.48.1`, `golang.org/x/image v0.31.0`, `golang.org/x/crypto v0.31.0`.

**Milestone 2 — Static generation MVP** (iteration 1)
- `internal/staticgen/staticgen.go`: full implementation of `anatome static`.
  - Recursively scans `--path` for JPEG/PNG/GIF/WebP.
  - Generates thumb (480px), display (1600px), large (2560px) JPEG derivatives.
  - Writes `index.html` (landing), `albums/{slug}/index.html` (album page with masonry grid + lightbox).
  - Writes `assets/anatome.css` and `assets/anatome.js` (lightbox only, zero `/api/v1` calls).
  - Writes `anatome-static-manifest.json` tracking all generated albums.
  - Re-run adds albums; duplicate slug without `--force` returns error; `--force` overwrites; `--clean` removes old files first.
- `internal/staticgen/staticgen_test.go`: tests for output structure, manifest, no-api-v1, duplicate protection, second-album add. **Tests now generate valid JPEGs via stdlib (previous hardcoded bytes were invalid).**

**Milestone 3 — Setup and auth** (iteration 2) ✅ **Verified via Go tests + live smoke test**
- `internal/auth`: bcrypt password hashing, SHA-256 token hashing, crypto-random tokens, slug validation (3-40 chars, `a-z0-9-`, reserved-slug blocklist). Unit tested.
- `internal/store`: `users`, `sessions`, `settings` accessors — create/lookup user, session create/lookup-by-token/delete, settings upsert, admin-exists / slug-taken / email-taken checks. Opaque IDs (`usr_…`, `ses_…`).
- `internal/api`: JSON handlers + middleware:
  - `GET /api/v1/setup` → `{"setup_needed":bool}`.
  - `POST /api/v1/setup` → create admin, persist site settings, auto-login; 403 once admin exists.
  - `POST /api/v1/session` (login), `DELETE /api/v1/session` (logout).
  - `GET /api/v1/users/me` (current user).
  - `GET /api/v1/slug-check?slug=` (availability + reason).
  - `Authenticate` middleware loads user from session cookie into context; `RequireAuth` rejects anon.
  - Session cookies: HttpOnly, SameSite=Lax, Secure when base-url is HTTPS, 30-day TTL, token stored only as hash.
- `internal/httpserver`: wires API routes + `csrfMiddleware` (same-origin Origin/Referer check on mutating requests; allows non-browser clients with no Origin).
- `internal/api/api_test.go`: setup flow, validation, login+me, slug-check. All passing.

### ⏳ Remaining (by milestone priority)

**Milestone 4 — Albums and uploads** (next)
- Album CRUD API (`/api/v1/albums`, `/api/v1/albums/{id}`) + access checks per visibility.
- Multi-file photo upload (`/api/v1/albums/{id}/photos`) with derivative generation — reuse `staticgen` resize logic (extract shared `internal/media` helper).
- Protected media routes that enforce album visibility.
- Album grid page (React) with masonry layout.

**Milestone 5 — Invites and signup**
**Milestone 6 — Comments and reactions**
**Milestone 7 — Popular and polish**

**Cross-cutting still pending:** React frontend (currently a placeholder `index.html`); only the embedded SPA shell exists. Frontend pages for `/setup`, `/login`, album views are not yet built — the API is ready for them.

### 🔜 Single best next step

**Implement Milestone 4 album CRUD + uploads.** Concretely:
1. Extract image resize logic from `internal/staticgen` into a shared `internal/media` package (thumb/display/large).
2. `internal/store`: add album + photo accessors (create/get/list/delete, access list).
3. `internal/api`: album CRUD handlers with visibility-based access checks (admin always; non-admin only if `allow_user_albums=true`).
4. Upload handler: validate MIME by sniffing, store original under media path, generate derivatives, strip GPS EXIF.
5. Protected media route `/api/v1/photos/{id}/{size}` enforcing visibility.
6. Tests for album creation, access control, and upload.
