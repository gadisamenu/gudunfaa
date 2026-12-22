# Oromo Community Cultural Archive

A community-led archive where Oromo people preserve, share and learn their language and culture. It starts with a community-built dictionary.

The product plan, decisions and feature checklist are in [PLAN.md](PLAN.md).

## Stack

| Part | Tech |
|---|---|
| API and worker | Go, chi, pgx + sqlc, River (Postgres job queue) |
| Database | PostgreSQL 17 (`pg_trgm` for spelling-tolerant search) |
| Web | SvelteKit 3, server-rendered, no client JavaScript |
| Local services | Docker Compose |

## Layout

```
backend/
  cmd/api        HTTP API (stateless, scale horizontally)
  cmd/worker     background jobs and event delivery (scale separately)
  cmd/ctl        operator tasks: migrate, set-role
  internal/
    identity     M1 accounts, roles, sessions
    catalog      M2 dictionary entries, senses, variants, regions, search
    contributions M3 submissions, corrections, review queue
    consent      M4 credits, sharing changes, removal requests, 30-day purge
    archive      M7 append-only version history
    events       transactional outbox + delivery between modules
    app          wires modules together (shared by api and worker)
    platform     config, db, http helpers, errors, CDN purging
    archtest     tests that enforce module boundaries
  migrations     SQL schema (goose), embedded in the binaries
  queries        SQL queries, one file per module (sqlc input)
web/             SvelteKit app; Afaan Oromoo at /, English at /en
deploy/          container support files
```

**Module rule:** each module owns the tables with its prefix (`catalog_…`, `identity_…`) and queries only those. Other modules call its Go service. `internal/archtest` fails the build if this is broken.

## Run locally

Requirements: Go 1.27+, Node 24+, Docker.

```sh
make migrate                      # start Postgres and apply migrations
make api                          # terminal 1: API on :8080
make worker                       # terminal 2: background worker
cd web && npm install && cd ..
make web                          # terminal 3: web app on http://localhost:5173
```

Create an admin (register first on the site, or through the API):

```sh
cd backend && DATABASE_URL=postgres://hambaa:hambaa@localhost:5432/hambaa?sslmode=disable \
  go run ./cmd/ctl set-role you@example.org admin
```

Add an entry (admins only, for seeding trusted word lists):

```sh
curl -X POST localhost:8080/api/v1/admin/entries \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"headword":"beekaa","sharing":"public",
       "senses":[{"definition":"wise, knowledgeable","definition_lang":"en"}],
       "variants":[{"form":"beka","kind":"spelling"}]}'
```

Or run everything in containers on http://localhost:3000: `make up`.

## Common tasks

| Task | Command |
|---|---|
| Run all tests | `make test` (integration tests reset the `hambaa_test` database) |
| Tests + vet + type checks | `make check` |
| After editing `queries/` or `migrations/` | `make sqlc` |
| New migration | add `backend/migrations/0000N_name.sql` with `-- +goose Up` / `-- +goose Down` |

## API (v1)

| Method | Path | Who |
|---|---|---|
| POST | `/api/v1/auth/register`, `/auth/login`, `/auth/logout` | anyone |
| GET | `/api/v1/me` | signed in |
| GET | `/api/v1/regions` | anyone |
| GET | `/api/v1/entries` — browse A–Z (`?cursor=`, or `?from=` to start at a letter) or search (`?q=&page=`) | anyone; sharing level decides what is visible |
| GET | `/api/v1/entries/{id}` | anyone; sharing level decides |
| GET | `/api/v1/entries/{id}/history` | reviewer, admin |
| GET | `/api/v1/entries/{id}/credits` | anyone who can see the entry |
| POST | `/api/v1/entries/{id}/sharing` | credited contributors, reviewers, admins (D5 rules) |
| POST | `/api/v1/entries/{id}/removal-requests` | signed in |
| GET | `/api/v1/entries/{id}/used-in` — proverbs and works that use the word | anyone |
| GET | `/api/v1/proverbs` — browse (`?cursor=`, `?from=`) or search (`?q=&page=`) | anyone; sharing level decides |
| GET | `/api/v1/proverbs/{id}`, `/proverbs/{id}/credits` | anyone; sharing level decides |
| GET | `/api/v1/proverbs/{id}/history`, `/review/proverbs/{id}` | reviewer, admin |
| POST | `/api/v1/proverbs/{id}/sharing`, `/proverbs/{id}/removal-requests` | same rules as entries |
| GET | `/api/v1/works?collection=` — browse (`cursor`, `from`, `region`) or search (`q`, `page`); collections: riddle, folktale, song, history, custom, art, food, place | anyone; sharing level decides |
| GET | `/api/v1/works/{id}`, `/works/{id}/credits`; `/works/{id}/history`, `/review/works/{id}` (reviewer) | as for proverbs |
| POST | `/api/v1/works/{id}/sharing`, `/works/{id}/removal-requests` | same rules as entries |
| GET | `/api/v1/{entries,proverbs,works}/{id}/versions` — public history (when, credited name; no old text) | anyone who can see the item |
| GET | `/api/v1/search?q=` — every collection at once | anyone |
| GET | `/api/v1/daily`, `/stats`, `/map` | anyone |
| POST | `/api/v1/media` — multipart `file` plus speaker and consent fields; converted by the worker | signed in |
| GET | `/api/v1/media/{id}`, `/media/{id}/audio` (Range), `/{entries,proverbs,works}/{id}/media` | follows the item's visibility |
| POST | `/api/v1/reports` | signed in |
| GET | `/api/v1/learn/paths`, `/learn/paths/{slug}`; POST `/learn/steps/{id}/progress` | anyone; progress needs sign-in |
| POST/PUT/DELETE | `/api/v1/admin/learn/paths[/{id}]` | reviewer, admin |
| GET/POST | `/api/v1/admin/reports[/{id}/decision]`, `/admin/audit`, `/admin/users[/{id}/status, /{id}/role]`, `/admin/regions[/{id}]` | admin |
| GET/POST | `/api/v1/admin/backups`, `/admin/exports`, `/admin/exports/{id}/download` | admin |
| GET | `/api/v1/exports/public` — latest open export | anyone |
| GET | `/api/v1/review/submissions/counts`, `/review/removals/counts` | reviewer, admin |
| POST | `/api/v1/contributions` — `kind`: `new_entry`, `change_entry`, `new_proverb`, `change_proverb`, `new_work`, `change_work`; body carries `entry`, `proverb` or `work`, and optional `media` ids | signed in |
| GET | `/api/v1/contributions/mine`, `/contributions/{id}` | author (or reviewer) |
| PUT | `/api/v1/contributions/{id}`; POST `/contributions/{id}/withdraw` | author |
| GET | `/api/v1/review/submissions?status=`, `/review/removals?status=`, `/review/entries/{id}` | reviewer, admin |
| POST | `/api/v1/review/submissions/{id}/decision`, `/review/removals/{id}/decision` | reviewer, admin |
| POST | `/api/v1/admin/entries` — seed trusted word lists without review | admin |
| GET | `/healthz`, `/readyz` | load balancer |

Submissions return `item_type`, `title` and, once approved, `result_id` (the published entry or proverb).

Clients authenticate with `Authorization: Bearer <token>`. The web app keeps the token in an httpOnly cookie.

## Configuration

| Variable | Default | Used by |
|---|---|---|
| `DATABASE_URL` | — (required) | api, worker, ctl |
| `HTTP_ADDR` | `:8080` | api |
| `DB_MAX_CONNS` | `20` | api, worker |
| `PUBLIC_BASE_URL` | `http://localhost:5173` | worker (CDN purge URLs) |
| `CLOUDFLARE_ZONE_ID`, `CLOUDFLARE_API_TOKEN` | unset → purges are only logged | worker |
| `LOG_LEVEL` | `info` | api, worker |
| `MEDIA_DIR`, `DATA_DIR` | `data/media`, `data` | api, worker (files when no bucket is set) |
| `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | unset → local disk | api, worker |
| `FFMPEG`, `FFPROBE` | `ffmpeg`, `ffprobe` | worker |
| `PG_DUMP`, `PG_RESTORE` | `pg_dump`, `pg_restore` (may be `docker exec -i <container> pg_dump`) | worker |
| `API_URL` | `http://localhost:8080` | web |
| `BODY_SIZE_LIMIT` | `512K` (set `210M` for recordings) | web |
| `ORIGIN` | — (set in production) | web |

In production the Go API should not be reachable directly from the internet. It trusts `X-Forwarded-For` from the web server and CDN for rate limiting.
