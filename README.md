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
