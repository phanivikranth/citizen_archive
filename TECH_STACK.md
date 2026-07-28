# Citizen Archive — technology stack & accounts to set up

This document lists every external service and credential you need before deploying Citizen Archive.

## Summary

| Layer | Technology |
| --- | --- |
| Edge compute | **Cloudflare Workers** (two scripts: app + auth) |
| App runtime | **TinyGo → WebAssembly** via [syumai/workers](https://github.com/syumai/workers) |
| Auth runtime | **Node.js** + **Express** (`nodejs_compat` on Workers) |
| Frontend | **HTMX 2**, embedded **HTML templates**, vanilla **JavaScript** |
| Relational data | **Cloudflare D1** (SQLite) |
| Photo blobs | **Cloudflare R2** |
| Video hosting | **Cloudflare Stream** |
| Sessions | **Cloudflare Workers KV** |
| OAuth | **Google Cloud** + **GitHub** developer apps |

---

## 1. Cloudflare (required)

Create or use one Cloudflare account with Workers enabled (Free or Paid plan).

### Workers (×2)

| Worker | Directory | Purpose |
| --- | --- | --- |
| `citizen-archive` | repo root | App: pages, upload, search, Stream webhook |
| `citizen-archive-auth` | `auth-service/` | OAuth callbacks, user creation, session cookies |

**Obtain:** Cloudflare dashboard → Workers & Pages.

### D1 database (shared)

- **Binding name:** `DB`
- **Use:** `users`, `photos`, `videos` tables (see `migrations/0001_init.sql`)
- **Obtain:** `wrangler d1 create citizen-archive` → copy `database_id` into **both** `wrangler.toml` files
- **Apply schema:** `npm run db:migrate:local` (dev) and `wrangler d1 execute DB --remote --file=./migrations/0001_init.sql` (production)

### R2 bucket (photos)

- **Binding name:** `PHOTOS`
- **Use:** Original photo files only
- **Obtain:** R2 → Create bucket (e.g. `citizen-archive-photos`) → bind in app worker `wrangler.toml`

### KV namespace (sessions)

- **Binding name:** `SESSIONS`
- **Use:** Opaque session tokens (`session:<id>` → JSON `{ user_id, expires_at }`)
- **Obtain:** Workers → KV → Create namespace → copy id into **both** `wrangler.toml` files

### Cloudflare Stream (videos)

- **Use:** Direct creator upload, processing, playback, animated thumbnail GIFs, webhooks
- **Obtain:** Stream enabled on your account (may require billing)
- **Configure in app worker:**
  - **`STREAM_ACCOUNT_ID`** — Cloudflare account ID (dashboard URL or Overview)
  - **`STREAM_API_TOKEN`** — API token with Stream Edit permission (My Profile → API Tokens)
  - **`STREAM_WEBHOOK_SECRET`** — From Stream webhook settings when you register `POST https://<your-domain>/webhooks/stream`
  - **`STREAM_CUSTOMER_SUBDOMAIN`** — Your Stream customer subdomain (e.g. `customer-xxxxx` for thumbnail URLs)

### Custom domain & routing (production)

- **Use:** Same site origin for app + auth so the `ca_session` cookie is first-party
- **Obtain:** Cloudflare DNS + Workers routes, e.g.:
  - `citizenarchive.com/*` → app worker
  - `citizenarchive.com/auth/*` → auth worker
- Set **`APP_BASE_URL`** and **`AUTH_BASE_URL`** in both workers to your public URLs (same host, auth path prefix).

### Wrangler / CLI

- **Obtain:** `npm install` in repo root and `auth-service/`; authenticate with `wrangler login`

---

## 2. Google OAuth (required for “Continue with Google”)

| Item | Where |
| --- | --- |
| **Google Cloud project** | [console.cloud.google.com](https://console.cloud.google.com) |
| **OAuth consent screen** | APIs & Services → OAuth consent screen (External or Internal) |
| **OAuth 2.0 Client ID** | Credentials → Create → Web application |
| **Authorized redirect URI** | `https://<your-domain>/auth/google/callback` (and `http://localhost:8788/auth/google/callback` for local auth worker) |

**Secrets for auth worker:**

- `GOOGLE_CLIENT_ID`
- `GOOGLE_CLIENT_SECRET`

Set via `wrangler secret put` or `auth-service/.dev.vars` locally.

**Library:** `google-auth-library` (already in `auth-service/package.json`).

---

## 3. GitHub OAuth (required for “Continue with GitHub”)

| Item | Where |
| --- | --- |
| **GitHub OAuth App** | GitHub → Settings → Developer settings → OAuth Apps → New |
| **Authorization callback URL** | `https://<your-domain>/auth/github/callback` (and `http://localhost:8788/auth/github/callback` for local) |

**Secrets for auth worker:**

- `GITHUB_CLIENT_ID`
- `GITHUB_CLIENT_SECRET`

**Library:** `@octokit/rest` for profile fetch after token exchange (in `auth-service/package.json`).

---

## 4. Local development tooling (not cloud accounts)

| Tool | Version | Purpose |
| --- | --- | --- |
| **Node.js** | 20+ | Wrangler, auth worker |
| **Go** | 1.22+ | `go mod tidy`, workers-assets-gen |
| **TinyGo** | 0.35+ | Compile app worker to Wasm |
| **Wrangler** | 3.x | Dev server, deploy, D1/R2/KV |

---

## 5. Optional / not used in v1

- **JWT libraries** — Sessions are opaque KV keys, not JWTs
- **Separate photo CDN** — Photos served via app worker from R2
- **Passport.js** — Auth uses Express + direct OAuth libraries instead
- **External database** — D1 only

---

## 6. Environment variable checklist

### App worker (`.dev.vars` / secrets / `[vars]`)

| Variable | Required | Notes |
| --- | --- | --- |
| `APP_BASE_URL` | Yes | Public app URL |
| `AUTH_BASE_URL` | Yes | Public auth worker URL (same origin in prod) |
| `STREAM_ACCOUNT_ID` | For video | Cloudflare account ID |
| `STREAM_API_TOKEN` | For video | API token |
| `STREAM_WEBHOOK_SECRET` | For video | Stream webhook signing secret |
| `STREAM_CUSTOMER_SUBDOMAIN` | For video | Thumbnail / GIF URLs |

Bindings (not env vars): `DB`, `PHOTOS`, `SESSIONS`.

### Auth worker (`auth-service/.dev.vars` / secrets)

| Variable | Required |
| --- | --- |
| `APP_BASE_URL` | Yes |
| `AUTH_BASE_URL` | Yes |
| `GOOGLE_CLIENT_ID` | Yes |
| `GOOGLE_CLIENT_SECRET` | Yes |
| `GITHUB_CLIENT_ID` | Yes |
| `GITHUB_CLIENT_SECRET` | Yes |

Bindings: `DB`, `SESSIONS` (same IDs as app worker).

---

## 7. UI reference

Static design reference: **`citizen-archive-prototype.html`** in the repo root. The live app templates and `static/styles.css` are aligned to that prototype; behavior is wired to real D1/R2/Stream/KV and OAuth instead of placeholder JavaScript data.
