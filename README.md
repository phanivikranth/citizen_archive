# Citizen Archive

Community photo and video archive on Cloudflare Workers.

| Component | Path | Runtime |
| --- | --- | --- |
| App worker | repo root | TinyGo → Wasm ([syumai/workers](https://github.com/syumai/workers)) |
| Auth worker | [`auth-service/`](auth-service/) | Node.js + Express (`nodejs_compat`) |

UI: HTMX, Go `html/template`, and static assets. Design reference: [`citizen-archive-prototype.html`](citizen-archive-prototype.html).

**Accounts, bindings, and secrets:** see [`TECH_STACK.md`](TECH_STACK.md).

## Repository layout

```
cmd/worker/           App entrypoint
internal/             Config, DB, handlers, R2, Stream, KV, sessions
templates/            HTML templates
static/               CSS, JS (embedded)
migrations/           D1 schema
auth-service/         OAuth worker (Google + GitHub)
citizen-archive-prototype.html   Static UI mock (reference only)
```

## Prerequisites

- Node.js 20+
- Go 1.22+
- [TinyGo](https://tinygo.org/) 0.35+
- Wrangler 3.x (`npm install` pulls it in)
- Cloudflare account (Workers, D1, R2, KV, Stream)

## First-time setup

1. Clone the repo and install dependencies:

   ```bash
   npm install
   cd auth-service && npm install && cd ..
   go mod tidy
   ```

2. Create Cloudflare resources and replace placeholder IDs in **both** `wrangler.toml` files (`database_id`, KV `id`, R2 bucket name).

3. Copy env templates (do not commit the resulting files):

   ```bash
   cp .dev.vars.example .dev.vars
   cp auth-service/.dev.vars.example auth-service/.dev.vars
   ```

4. Apply the D1 schema locally:

   ```bash
   npm run db:migrate:local
   ```

5. Set production secrets with `wrangler secret put` (Stream, Google, GitHub — listed in `TECH_STACK.md`).

---

## Cloudflare dashboard setup (click-path)

Use this section once per Cloudflare account. Replace `YOUR_DOMAIN` (e.g. `citizenarchive.com`) when you reach DNS and routes.

### Before you open the dashboard (local)

```bash
npm install
cd auth-service && npm install && cd ..
go mod tidy
wrangler login
cp .dev.vars.example .dev.vars
cp auth-service/.dev.vars.example auth-service/.dev.vars
```

### 1 — Account ID (needed for Stream API)

| | |
| --- | --- |
| **Open** | [dash.cloudflare.com](https://dash.cloudflare.com) → select your account |
| **Click** | **Workers & Pages** (left sidebar) → any worker, or **Account Home** → **Account ID** in the right-hand summary |
| **Copy** | **Account ID** (32-character hex) → `.dev.vars` as `STREAM_ACCOUNT_ID=` |

### 2 — D1 database (shared by both workers)

| | |
| --- | --- |
| **Open** | **Workers & Pages** → **D1 SQL Database** |
| **Click** | **Create database** |
| **Enter** | Name: `citizen-archive` → **Create** |
| **Click** | The new database → **Settings** (or database overview) |
| **Copy** | **Database ID** (UUID) |
| **Paste into** | `wrangler.toml` → `database_id` under `[[d1_databases]]` |
| **Also paste into** | `auth-service/wrangler.toml` → same `database_id` (must match) |

Apply schema (local dev):

```bash
npm run db:migrate:local
```

Production schema (when ready):

```bash
wrangler d1 execute DB --remote --file=./migrations/0001_init.sql
```

### 3 — R2 bucket (photos only)

| | |
| --- | --- |
| **Open** | **R2 Object Storage** (left sidebar) |
| **Click** | **Create bucket** |
| **Enter** | Bucket name: `citizen-archive-photos` (or your name — update `wrangler.toml` `bucket_name` to match) |
| **Click** | **Create bucket** |

No UUID to copy; binding uses the bucket **name** in `wrangler.toml` under `[[r2_buckets]]`.

### 4 — KV namespace (sessions, shared by both workers)

| | |
| --- | --- |
| **Open** | **Workers & Pages** → **KV** |
| **Click** | **Create a namespace** |
| **Enter** | Name: e.g. `citizen-archive-sessions` → **Add** |
| **Copy** | **Namespace ID** (UUID) from the list |
| **Paste into** | `wrangler.toml` → `id` under `[[kv_namespaces]]` |
| **Also paste into** | `auth-service/wrangler.toml` → same `id` |

### 5 — Stream (videos)

| | |
| --- | --- |
| **Open** | **Stream** (left sidebar). Enable / subscribe if prompted (billing may apply). |
| **Note** | Your **customer subdomain** appears in Stream video URLs (e.g. `customer-xxxxx.cloudflarestream.com`). |
| **Paste into** | Root `wrangler.toml` `[vars]` → `STREAM_CUSTOMER_SUBDOMAIN = "customer-xxxxx"` (subdomain label only, without `.cloudflarestream.com`) |

**API token (Stream uploads from the app worker):**

| | |
| --- | --- |
| **Open** | Profile (top right) → **My Profile** → **API Tokens** |
| **Click** | **Create Token** → use **Edit Cloudflare Stream** template (or custom token with Stream **Edit**) |
| **Scope** | Your account + Stream |
| **Copy** | Token once (shown only once) |
| **Paste into** | `.dev.vars` → `STREAM_API_TOKEN=` (local) or `wrangler secret put STREAM_API_TOKEN` (production) |

**Webhook (after the app worker is deployed to a public URL):**

| | |
| --- | --- |
| **Open** | **Stream** → **Webhooks** (or **Settings** → webhooks, depending on UI) |
| **Click** | **Add webhook** / **Create** |
| **Enter** | URL: `https://YOUR_DOMAIN/webhooks/stream` |
| **Copy** | **Signing secret** the dashboard shows |
| **Paste into** | `.dev.vars` / secret → `STREAM_WEBHOOK_SECRET=` |

### 6 — Deploy both workers

From repo root (app worker):

```bash
npm run build
wrangler deploy
```

From auth service:

```bash
cd auth-service
wrangler deploy
cd ..
```

After first deploy, note each worker’s `*.workers.dev` URL for testing, or skip to custom domain below.

### 7 — Custom domain and routes (same origin for cookies)

Goal: `https://YOUR_DOMAIN` → app worker, `https://YOUR_DOMAIN/auth/*` → auth worker.

| | |
| --- | --- |
| **Open** | **Workers & Pages** → select worker **`citizen-archive`** |
| **Click** | **Settings** → **Domains & Routes** (or **Triggers** → **Routes** in older UI) |
| **Click** | **Add** → **Custom domain** → `YOUR_DOMAIN` (and optionally `www`) |
| **Repeat** | **Workers & Pages** → **`citizen-archive-auth`** → **Add route** |
| **Enter** | Route pattern: `YOUR_DOMAIN/auth/*` (zone must be on Cloudflare DNS) |

Update both `wrangler.toml` `[vars]` (and secrets) for production:

```toml
APP_BASE_URL = "https://YOUR_DOMAIN"
AUTH_BASE_URL = "https://YOUR_DOMAIN"
```

(Auth routes are still `/auth/google`, etc.; the auth worker owns the `/auth/*` route on the same host.)

### 8 — OAuth redirect URLs (Google + GitHub)

Not in Cloudflare — register these after you know `YOUR_DOMAIN`:

| Provider | Redirect URI |
| --- | --- |
| Google | `https://YOUR_DOMAIN/auth/google/callback` |
| GitHub | `https://YOUR_DOMAIN/auth/github/callback` |

Local dev (auth on port 8788):

- `http://localhost:8788/auth/google/callback`
- `http://localhost:8788/auth/github/callback`

Put client IDs/secrets in `auth-service/.dev.vars` or `wrangler secret put` from `auth-service/`. Details: [`TECH_STACK.md`](TECH_STACK.md).

---

## Screenshot checklist (side-by-side verification)

When pairing this guide with screenshots (for your runbook or team onboarding), capture **left: dashboard**, **right: repo file or terminal**. Use this table so nothing is missed.

| ✓ | Screenshot label | Dashboard path | Right side should show |
| --- | --- | --- | --- |
| ☐ | **Account overview** | Account Home / Workers overview with **Account ID** visible | `.dev.vars` line `STREAM_ACCOUNT_ID=` filled |
| ☐ | **D1 created** | D1 → database `citizen-archive` overview | Both `wrangler.toml` files with same `database_id` |
| ☐ | **D1 schema** | (optional) D1 → Console after migration | Terminal: `npm run db:migrate:local` success |
| ☐ | **R2 bucket** | R2 → bucket list with `citizen-archive-photos` | App `wrangler.toml` `bucket_name` matches |
| ☐ | **KV namespace** | KV list with namespace ID column | Both `wrangler.toml` files with same KV `id` |
| ☐ | **Stream enabled** | Stream home / first video or upload UI | `STREAM_CUSTOMER_SUBDOMAIN` in `wrangler.toml` |
| ☐ | **API token** | API Tokens list (token name visible, secret redacted) | `STREAM_API_TOKEN` set (never screenshot the secret value) |
| ☐ | **Stream webhook** | Stream webhooks with your URL | `STREAM_WEBHOOK_SECRET` set (redact in screenshot) |
| ☐ | **App worker deploy** | Workers → `citizen-archive` → Deployments tab | Terminal: `wrangler deploy` success |
| ☐ | **Auth worker deploy** | Workers → `citizen-archive-auth` → Deployments | Terminal: `wrangler deploy` from `auth-service/` |
| ☐ | **App route** | `citizen-archive` → Domains & Routes → `YOUR_DOMAIN` | Browser: `https://YOUR_DOMAIN/` loads |
| ☐ | **Auth route** | `citizen-archive-auth` → route `YOUR_DOMAIN/auth/*` | Browser: Log In → Google/GitHub redirect starts |
| ☐ | **OAuth apps** | Google Cloud + GitHub OAuth app settings | Callback URLs match table in section 8 |

---

## One-shot setup script (Wrangler CLI)

Dashboard steps above are the source of truth; this script mirrors them for copy-paste. Run from repo root after `wrangler login`. **Review output UUIDs** and paste into both `wrangler.toml` files before continuing.

```bash
# --- D1 ---
wrangler d1 create citizen-archive
# Copy database_id from output → wrangler.toml + auth-service/wrangler.toml

npm run db:migrate:local
# Production: wrangler d1 execute DB --remote --file=./migrations/0001_init.sql

# --- R2 (bucket name must match wrangler.toml) ---
wrangler r2 bucket create citizen-archive-photos

# --- KV ---
wrangler kv namespace create SESSIONS
# Copy id from output → both wrangler.toml files ([[kv_namespaces]] id = "...")

# --- Secrets (app worker, repo root) ---
wrangler secret put STREAM_API_TOKEN
wrangler secret put STREAM_WEBHOOK_SECRET
# STREAM_ACCOUNT_ID can stay in [vars] or wrangler secret put STREAM_ACCOUNT_ID

# --- Secrets (auth worker) ---
cd auth-service
wrangler secret put GOOGLE_CLIENT_ID
wrangler secret put GOOGLE_CLIENT_SECRET
wrangler secret put GITHUB_CLIENT_ID
wrangler secret put GITHUB_CLIENT_SECRET
cd ..

# --- Deploy ---
npm run build && wrangler deploy
cd auth-service && wrangler deploy && cd ..

# --- Then in dashboard: Stream webhook URL, custom domains/routes, OAuth redirect URIs ---
```

---

## Development

App worker (default port **8787**):

```bash
npm start
```

Auth worker (port **8788**):

```bash
cd auth-service
npm run dev
```

Build the Wasm bundle:

```bash
npm run build
```

In production, route `/auth/*` to the auth worker and all other paths to the app worker on the **same custom domain** so the session cookie stays first-party.

## Stream webhooks

Register `POST https://<your-domain>/webhooks/stream` in the Cloudflare Stream dashboard and set `STREAM_WEBHOOK_SECRET` to match.

## Architecture notes

- Sessions are opaque KV entries (`ca_session` cookie), not JWTs.
- Photos: multipart upload → R2 + D1.
- Videos: Stream direct upload → D1 (`pending`) → webhook marks `ready`.
- SQL lives only under `internal/db`.
