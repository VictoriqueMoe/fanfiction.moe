# fanfiction.moe

<p align="center">
  <img src="https://waifuvault.moe/f/2076c25a-2637-45af-bd6b-bc3a9d4d9a45/featherine%20augustus%20aurora.png" alt="Umineko City of Books" width="900">
</p>

<p align="center">
  <sub>
    Artwork by <a href="https://m.twitch.tv/meru">Meru</a>, also used as the site's link preview image (<code>frontend/public/Featherine.jpg</code>). It is not covered by the AGPL and all rights to it stay with the artist.
  </sub>
</p>

# Welcome to fanfiction.moe

This is the source code of the site, backend and frontend. you can find all the info you need below.

This is a community fanfiction archive that allows people to post and read multi-chapter stories across anime, books, comics, films, games and TV fandoms, plus original universes with wiki-style lore pages.

## Features

- **Works and chapters**: post, edit and browse filterable stories with ratings, tags, warnings, kudos and view counts.
- **Reader**: chapter drafts in TipTap, reader layout with remembered position and reading progress.
- **Fandoms**: typed categories per media type with aliases and a staff wrangling queue.
- **Characters and pairings**: character profiles, cast lists, relationships and pending-character proposals.
- **Series**: ordered story collections.
- **Universes and lore**: user universes with linked works, characters and wiki-like lore pages.
- **Shelf**: private bookmarks, followed works and series, reading history.
- **Subscriptions**: follow users, works, series, categories, characters and universes; drives notifications.
- **Comments**: threaded comments on works, lore, characters and announcements, with mentions and content filter.
- **Letters**: 1:1 messages and group rooms over a WebSocket hub.
- **Announcements**: site-wide posts with comments.
- **Search and browse**: full-text search plus fandom/genre/rating filters.
- **Import / export**: ingest AO3 URLs, EPUB, DOCX, ODT, TXT and backups into drafts; download stories as EPUB or HTML.
- **External metadata**: `List` + `Fetch` engines (AniList, ComicVine, Wikidata and others) feeding the listed-fandom queue.
- **Moderation and admin**: reports, blocks, role-based permissions, audit log, invites, banned-GIF list, genre and site settings.
- **Auth**: email + password, invites, email verify/reset, TOTP two-factor with recovery and trusted-device cookies, sessions.

## Tech Stack

**Backend.** Go 1.27, Fiber v3, PostgreSQL 18 via `jackc/pgx/v5`, goose for migrations, sqlc for generated queries, testcontainers-go for DAO tests, Valkey (app cache), zerolog, bluemonday, goldmark, S3-compatible storage, mockery + staticcheck + go-arch-lint as `go tool` directives.

**Frontend.** React 19, TypeScript 7, Vite 8, React Router v8 (`react-router`, not `react-router-dom`), TanStack Query v5, TipTap 3, DOMPurify + marked, Vitest 5 with Testing Library, oxlint and oxfmt.

**Infrastructure.** Docker multi-stage build (Node build stage, Go build stage, Alpine runtime with FFmpeg and libwebp-tools), Postgres + Valkey cache services, session auth on httpOnly cookies.

## Architecture

Single Go binary embeds the compiled Vite bundle (`static/`) and serves both the SPA and the JSON API from one process.

```mermaid
flowchart TB
    Browser["Browser (React 19)<br/>session cookie + WebSocket"]
    Capacitor["Fiber v3 app<br/>middleware chain + metrics"]
    Routes["routes<br/>public_routes.go"]
    Controllers["controllers<br/>HTTP to DTO"]
    Middleware["middleware<br/>auth, rate limit, guards"]
    Services["services (61 pkgs)<br/>fanfic, character, chat..."]
    Store["store<br/>wiring only"]
    Integrations["integrations<br/>cache, email, storage"]
    Settings["settings<br/>DB-backed config"]
    Repo["repository<br/>tx + cache seam"]
    DAO["dao (4 pkgs)<br/>all SQL + sqlcgen"]
    DB[("PostgreSQL<br/>UUID, JSONB, CITEXT")]
    Kernel["kernel<br/>model, config, utils"]

    Browser --> Capacitor
    Capacitor --> Routes
    Routes --> Controllers
    Controllers --> Services
    Controllers --> Middleware
    Middleware --> Services
    Services --> Repo
    Services --> Integrations
    Services --> Settings
    Store --> Repo
    Store --> DAO
    Repo --> DAO
    Repo --> Integrations
    DAO --> DB
    Services --> Kernel
    DAO --> Kernel
    Repo --> Kernel
```

Controllers parse HTTP, services hold business rules, repositories own transactions and caching, DAOs own SQL (mostly sqlc-generated). Layer boundaries are enforced by go-arch-lint in CI.

Live view: [interactive architecture graph](https://victoriquemoe.github.io/fanfiction.moe/) with the [declared rules](https://victoriquemoe.github.io/fanfiction.moe/#rules). It rebuilds from `main` on every merge via `.github/workflows/archgraph.yml`, so it stays ahead of any diagram pasted here.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the full component map, request lifecycle and per-layer rules.

## Getting Started

### Prerequisites

- Go 1.27+
- Node.js LTS
- Docker (Postgres + Valkey containers, DAO tests via testcontainers-go)
- FFmpeg (`ffmpeg`, `ffprobe`) and libwebp-tools (`cwebp`, `dwebp`, `webpmux`)
- goose CLI only if you author migrations

### Environment

Two files next to each other:

- `postgres.env` from `postgres.env.example` (Postgres bootstrap credentials).
- `.env` from `.env.example` (everything else). Key vars: `BASE_URL`, `UPLOAD_DIR`, `LISTEN_ADDR` (`:4330` by default), `COMICVINE_API_KEY` (optional, enables the comics fandom list), `JIKAN_URL` (optional, a Jikan server that fills in anime and manga casts from MyAnimeList when AniList has none; `docker-compose.jikan.yml` joins a Jikan running as its own compose project on the external `jikan` network and points this at it), `TOTP_ENCRYPTION_KEY` (required, base64 of 32 random bytes), `POSTGRES_*` / `DATABASE_URL`.

### Running Locally

Build the frontend once first. `server.go` embeds `static/*`, so nothing Go-side compiles on a fresh clone until `static/` exists:

```bash
cd frontend
npm ci
npm run build   # writes ../static/
```

Start only Postgres + Valkey in Docker, run the app on the host:

```bash
docker compose up -d postgres valkey-cache

go run .
```

```bash
cd frontend
npm run dev
```

Work against `http://localhost:5180` (Vite dev server, proxies `/api`, `/api/v1/ws`, `/uploads` to `:4330`). Hitting `:4330` directly serves the last `npm run build` output.

Or run the full stack in Docker:

```bash
docker compose up -d --build fanfiction-moe
```

Visit `http://localhost:2330` (mapped from container `:4330`). The first user to register becomes admin.

## Database and Migrations

Migrations live in `internal/db/migrations/` and run automatically on startup via goose (`db.Migrate` in `internal/db/db.go`).

Create a new one with the goose CLI so the timestamp format stays consistent:

```bash
goose -dir internal/db/migrations create <name> sql
```

Then fill in the `-- +goose Up` / `-- +goose Down` sections. Regenerate sqlc after every migration:

```bash
./scripts/regen_sqlc.sh
```

`sqlc.yaml` reads `internal/db/migrations` as its schema, so a renamed column breaks generation with the query named instead of breaking at runtime.

Inspect the DB (host-side, via the mapped port):

```bash
psql -h localhost -p 5008 -U fanfiction -d fanfiction
```

## Development Workflow

Backend (repo root):

```bash
go build ./...
go vet ./...
go tool staticcheck ./...
go tool go-arch-lint check
go test ./...
./scripts/test.sh        # regen mocks + vet + staticcheck + arch rules + tests
./scripts/regen_mocks.sh # regen mockery mocks only
./scripts/regen_sqlc.sh  # expand templates + regen sqlc
```

Frontend (from `frontend/`):

```bash
npm run dev
npm run typecheck
npm test
npm run lint
npm run format
npm run build   # tsc + vite build into ../static/
```

`static/` must exist before backend builds or tests that compile the root package. DAO tests need Docker running (real Postgres via testcontainers-go).
