# tnwks-packing-api

Tiny Go service that backs the **editable, multi-user lists** on the Van Trip
page of the sites platform (`sites.tnwks.us/van-trip-colorado-2026/`): the
**packing list** and the **to-do (action items) list**.

The trip site is an otherwise-static Angular SPA. These two lists are its
shared, mutable state, so they need a server and a real store — this is that
server. Both lists are the same shape (an ordered, categorized, checkable list),
so the service serves them as two instances of one resource over two Postgres
tables, exposed under `/items*` and `/todos*`.

## Auth model

This service does **no** authentication of its own. It is only ever reached
through the cluster ingress, which gates its path
(`/van-trip-colorado-2026/api/*`) behind oauth2-proxy — the same Cognito session
that gates the private `budget.json`. By the time a request reaches the service
it is already authenticated. The service reads the `X-Auth-Request-Email` header
oauth2-proxy injects only to stamp *who* last changed an item.

Because the API is served same-origin under the project's path, the browser's
existing `.tnwks.us` session cookie is sent automatically — no CORS, no tokens.

## API

The ingress strips the `/van-trip-colorado-2026/api` prefix, so the service sees
bare paths:

The packing list and the to-do list share an identical surface — `/items*` for
packing, `/todos*` for to-dos:

| Method | Path             | Purpose                                            |
|--------|------------------|----------------------------------------------------|
| GET    | `/items`         | List all live packing items (also the auth probe)  |
| POST   | `/items`         | Add a packing item `{category, label}`             |
| PATCH  | `/items/{id}`    | Update any of `{checked, label, category}`         |
| DELETE | `/items/{id}`    | Soft-delete a packing item                         |
| POST   | `/items/reorder` | Persist a new order `{ids: [...]}` (returns the reordered list) |
| GET    | `/todos`         | List all live to-do items (also the auth probe)    |
| POST   | `/todos`         | Add a to-do item `{category, label}`               |
| PATCH  | `/todos/{id}`    | Update any of `{checked, label, category}`         |
| DELETE | `/todos/{id}`    | Soft-delete a to-do item                           |
| POST   | `/todos/reorder` | Persist a new order `{ids: [...]}` (returns the reordered list) |
| GET    | `/healthz`       | Liveness/readiness (always 200)                    |

A list response is `{items: [...], categories: [...]}` — the items plus the
ordered **sections**. Per-item rows + single-item PATCH mean two people editing
different items (or even different attributes of the same item) never clobber
each other.

### Sections (categories)

Sections used to be implicit — derived from the distinct `category` strings on
the items — but an empty or newly-created section has no item to derive from, so
sections are first-class rows. Items are keyed to a section **by name**
(`item.category == category.name`). The same `/items*` and `/todos*` shape
applies:

| Method | Path                       | Purpose                                                       |
|--------|----------------------------|---------------------------------------------------------------|
| POST   | `/{base}/categories`         | Create an (empty) section `{name}` — `409` on duplicate name |
| PATCH  | `/{base}/categories/{id}`    | Rename `{name}` — bulk-renames the section's items in one tx  |
| DELETE | `/{base}/categories/{id}`    | Soft-delete the section **and all its items** in one tx       |
| POST   | `/{base}/categories/reorder` | Persist a new section order `{ids: [...]}`                    |

Every category endpoint returns the full `{items, categories}` payload so the
client reconciles in one round trip (like `/{base}/reorder`).

## Storage

Four tables, auto-migrated on startup: `packing_items` + `todo_items` and their
`*_categories` siblings. On a genuinely empty item table the service seeds the
initial list from `seed.go` (`packingSeed` and `todoSeed`, lifted from the
Obsidian vault notes — the packing list minus its "To Purchase Before Trip"
section, and the action-items list with its "✅ Done" section pre-checked). The
seed runs once. On every startup `ensureCategories` idempotently backfills a
section row for any distinct live item category that lacks one, so the seeded
sections become real, editable rows on first rollout.

## Configuration

| Env var             | Default                                        | Notes                                  |
|---------------------|------------------------------------------------|----------------------------------------|
| `DATABASE_URL`      | —                                              | Full DSN; overrides the discrete vars  |
| `POSTGRES_USER`     | `app`                                          | From the CNPG `postgres-app` secret    |
| `POSTGRES_PASSWORD` | —                                              | From the CNPG `postgres-app` secret    |
| `POSTGRES_SERVER`   | `postgres-rw.databases.svc.cluster.local`      |                                        |
| `POSTGRES_PORT`     | `5432`                                          |                                        |
| `POSTGRES_DB`       | `vantrip`                                       |                                        |
| `POSTGRES_SSLMODE`  | `prefer`                                        | `disable` for a local dev Postgres     |
| `PORT`              | `8080`                                          |                                        |

## Local development

```bash
docker run -d --rm --name pg \
  -e POSTGRES_PASSWORD=test -e POSTGRES_DB=vantrip \
  -p 55432:5432 postgres:16-alpine

POSTGRES_USER=postgres POSTGRES_PASSWORD=test \
POSTGRES_SERVER=localhost POSTGRES_PORT=55432 \
POSTGRES_DB=vantrip POSTGRES_SSLMODE=disable \
go run .

curl localhost:8080/items
```

```bash
go vet ./... && go test ./...
```

## Deployment

`main` pushes build `ghcr.io/it3e/tnwks-packing-api:main` (and `:sha-…`) via
GitHub Actions; a release tag `vX.Y.Z` also pushes `:X.Y.Z`. The Kubernetes manifests (Deployment, Service, Ingress, and the
CNPG `vantrip` Database) live in **tnwks-ops** under
`kubernetes/apps/production/packing-api/`.

## Workflow

This repo follows the app-repo standard in tnwks-ops
(`docs/development/app-repos.md`); `AGENTS.md` has the short version.

- Changes go through PRs, never straight to `main`. Merge only when every
  check is green (`gh-merge-safe.sh <pr> iT3E/tnwks-packing-api`).
- `task precommit:init` installs the hooks: betterleaks, the privacy
  denylist (staged files, git identity, commit message) and gofmt.
- Each PR adds a Changie fragment (`changie new`) or carries the
  `skip-changelog` label. Merging fragments cuts a release (`vX.Y.Z` tag,
  GitHub Release, image `:X.Y.Z`).
- Renovate keeps Go modules, the Dockerfile's base images (pinned by
  digest), Actions and hooks current. Patch, digest and non-0.x minor
  updates merge themselves once CI is green; majors wait for review on the
  Renovate Dashboard issue.
