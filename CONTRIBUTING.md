# Contributing to fanfiction.moe

Thanks for wanting to help. This page covers what a pull request needs before it can be merged.

## Licence

fanfiction.moe is released under the GNU Affero General Public License v3.0 (see [LICENCE](LICENCE)). By opening a pull request you agree that your contribution is released under the same licence.

## Hand-written code only

All source code in this repository is written by hand, as [PROVENANCE.md](PROVENANCE.md) explains. Contributions follow the same rule, so pull requests containing code produced by generative AI or an AI coding assistant are not accepted.

## Getting set up

Follow [Getting Started](README.md#getting-started) in the README. It lists the prerequisites (Go 1.27+, Node.js LTS, Docker, FFmpeg and libwebp-tools), the two env files to copy, and how to run the backend and the Vite dev server. Build the frontend once with `cd frontend && npm ci && npm run build` before building or testing anything Go-side, because the server embeds `static/`.

## How the code is laid out

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) before changing how the backend or frontend is structured. The main rules are below.

- Backend requests flow controller → service → repository → DAO. Controllers parse HTTP and call services; services hold the business rules and never write SQL or open transactions; repositories own transactions and the cache; DAOs hold all SQL, one domain per file.
- `go tool go-arch-lint check` enforces these boundaries from [.go-arch-lint.yml](.go-arch-lint.yml). A new Go package must be added to one of its components, or the check fails.
- The frontend has its own layers (render, data hooks, pure code, API adapters, platform), enforced by oxlint and described in the Frontend section of the architecture document.

## Generated code

Three kinds of file are generated and committed, each with a `Code generated ... DO NOT EDIT.` header. Never edit them by hand. Change the input, regenerate, and commit the result with your change.

| Generated files                                                | Input                                                                          | Regenerate with            |
|----------------------------------------------------------------|--------------------------------------------------------------------------------|----------------------------|
| `*_mock.go`                                                    | interfaces listed in `.mockery.yml`                                            | `./scripts/regen_mocks.sh` |
| `internal/dao/sqlcgen/*.go`                                    | queries in `internal/dao/queries`, checked against the migrations              | `./scripts/regen_sqlc.sh`  |
| `internal/dao/queries/gen/*.sql`, `internal/dao/*_bind_gen.go` | templates in `internal/dao/queries`, expanded by `internal/dao/queries/expand` | `./scripts/regen_sqlc.sh`  |

CI reruns both scripts and fails if the committed output differs from what they produce.

## Database migrations

Migrations live in `internal/db/migrations/` and run automatically on startup. Create one with `goose -dir internal/db/migrations create <name> sql`, fill in both the `-- +goose Up` and `-- +goose Down` sections, then run `./scripts/regen_sqlc.sh`.

## Code style

The formatters and linters settle most questions. These rules apply on top of them.

- No code comments. Tests keep their `given` / `when` / `then` markers.
- Every `if` uses braces, with its body on its own line.
- No `.forEach`. Use `for...of` in TypeScript and `range` in Go.
- No function whose whole body is a one-line call to something else. Call that thing directly where it is used.
- UK spelling everywhere, identifiers and UI text included (colour, behaviour, organise).

## Before you open a pull request

CI runs on every pull request to `main`, and every check must pass. Run the same checks locally first.

### Backend

Run these from the repository root.

```bash
go vet ./...
go tool staticcheck ./...
go tool go-arch-lint check
./scripts/regen_sqlc.sh
./scripts/regen_mocks.sh
go build ./...
go test ./...
bash scripts/security.sh
```

After the two regeneration scripts, `git status` must show no changes you have not committed. `./scripts/test.sh` runs mock regeneration, vet, staticcheck, the architecture check and the tests in one go. DAO tests need Docker running. `scripts/security.sh` runs govulncheck, gosec and gitleaks.

### Frontend

Run these from `frontend/`.

```bash
npm ci
npm run format
npm run lint
node scripts/check-css-tokens.mjs
npm run test:coverage
npm run build
```

`npm run lint` fails on any warning, not only errors. `check-css-tokens.mjs` fails on any colour written in a `.css` file outside `src/styles/variables.css`. `npm run format:fix` and `npm run lint:fix` fix what they can.

### Docs

Run `node scripts/check-links.mjs` from the repository root. It fails if a relative link or anchor in any Markdown file does not resolve.

### Spelling

Run `node scripts/check-spelling.mjs` from the repository root. It fails on US spellings in code, UI text and docs. If CSS, a library or an API chose the name, add it to `OUTSIDE_NAMES` in that script, or to `OUTSIDE_WORDS` with the file it is in if it is an ordinary word.

## Pull requests

Open pull requests against `main`. Everything merged into `main` is deployed straight to the live site, so every pull request is reviewed by the maintainer (see [CODEOWNERS](.github/CODEOWNERS)) before it is merged.
