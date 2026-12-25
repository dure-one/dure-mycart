[English](README.md) | [한국어](README.ko.md)

<h1 align="center">dure-mycart</h1>

<p align="center">
  <img src="docs/logo.svg" alt="dure-mycart" width="120" height="120">
</p>

<p align="center">
  E-commerce platform with integrated XMPP customer support — Go + SvelteKit single-binary application.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License: MIT"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27"></a>
  <a href="https://svelte.dev/"><img src="https://img.shields.io/badge/SvelteKit-Svelte_5-FF3E00?style=for-the-badge&logo=svelte&logoColor=white" alt="SvelteKit Svelte 5"></a>
  <a href="https://www.sqlite.org/"><img src="https://img.shields.io/badge/SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white" alt="SQLite"></a>
  <a href="https://www.postgresql.org/"><img src="https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL"></a>
  <a href="prosody-mycart-stack/docker-compose.yml"><img src="https://img.shields.io/badge/Docker_Compose-stack-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose"></a>
  <a href="https://xmpp.org/"><img src="https://img.shields.io/badge/XMPP-Prosody_13.0-5cb85c?style=for-the-badge&logo=xmpp&logoColor=white" alt="XMPP Prosody 13.0"></a>
</p>

**A production-ready e-commerce system built as a downstream fork of [nikescar/mycart:main_dure](https://github.com/nikescar/mycart/tree/main_dure), which derives from [shurco/mycart:main](https://github.com/shurco/mycart). Runs from a single binary with embedded frontends, supports dual database backends (SQLite/PostgreSQL), and includes a complete XMPP-based customer support system powered by Prosody.**

<table>
<tr><td><b>Single binary</b></td><td>Embedded admin and store frontends via <code>go:embed</code>. No separate Node.js runtime in production.</td></tr>
<tr><td><b>Dual database</b></td><td>SQLite (zero-config default) and PostgreSQL with identical feature parity. Switch at runtime via environment variables.</td></tr>
<tr><td><b>XMPP customer support</b></td><td>Responder system with MAM sync, workflow automation, and admin panel. Integrates Prosody 13.0 with QUIC and Direct TLS.</td></tr>
<tr><td><b>sqlc type-safe queries</b></td><td>sqlc-generated type-safe query layer by default. Raw SQL available as an opt-in build tag. Both backends support SQLite + PostgreSQL with identical test suites.</td></tr>
<tr><td><b>Product variants</b></td><td>Advanced product configuration inherited from upstream with extended workflow and responder integrations.</td></tr>
<tr><td><b>S3 image storage</b></td><td>S3-compatible image backend (AWS S3, Cloudflare R2, MinIO, etc.). Images uploaded and served from S3. Sync tool reconciles all product and description images. Configurable via admin settings panel.</td></tr>
<tr><td><b>Product taxonomy</b></td><td>Shopify-compatible category system via jsdelivr CDN. Custom category trees supported. Attribute selection per category. Admin panel and public API.</td></tr>
</table>

---

## Quick Start

| Command | Purpose |
|---------|---------|
| `./dure-mycart init` | Initialize database and config |
| `./dure-mycart serve` | Start HTTP server (port 8080) |
| `./dure-mycart install --email <email> --password <pass> --domain <domain>` | CLI-based installation |

**Docker (Recommended):**

```bash
cd prosody-mycart-stack
cp .env.example .env
# Edit .env: set XMPP_DOMAIN, MYCART_DOMAIN, XMPP_ADMIN
docker compose up -d
```

**Build from source:**

```bash
git clone https://github.com/dure-one/dure-mycart.git
cd dure-mycart
go build -o dure-mycart ./cmd
./dure-mycart init
./dure-mycart serve
```

**Download binary:**

```bash
curl -L https://github.com/dure-one/dure-mycart/releases/latest/download/dure-mycart-linux-amd64 -o dure-mycart
chmod +x dure-mycart
./dure-mycart init && ./dure-mycart serve
```

---

## Architecture

Application layers inside `internal/`:

```mermaid
flowchart TD
    subgraph Entry
        CMD["cmd/main.go"]
    end

    subgraph Core ["internal/app.go · server.go"]
        APP["Fiber app setup\nACME · static · embed"]
        ROUTES["routes/\nAdmin · Public · Site · Swagger"]
        MW["middleware/\nJWT · CORS · rate-limit"]
        WAF["waf/\nrequest filtering"]
    end

    subgraph Handlers ["internal/handlers/"]
        PUB["public/\nstore · SEO · payments\nwebhooks · well-known"]
        PRIV["private/\nadmin API · responder\nsellerinfo · digitalfiles\nS3 image sync\ncategory system"]
    end

    subgraph QueryLayer ["internal/queries/"]
        Q["raw SQL\n(opt-in)"]
        SQLC["sqlcgen/\n(default)"]
    end

    subgraph DB ["database backends"]
        SQ[("SQLite")]
        PG[("PostgreSQL")]
    end

    subgraph Features ["internal/ features"]
        SEO["seo/\nsitemap · robots · llms.txt"]
        RESP["responder/\nXMPP MAM worker · cron"]
        WOOK["webhook/\npayment events"]
        MAIL["mailer/"]
        CERT["certexport/\nACME TLS share → xmpp-proxy"]
    end

    CMD --> APP
    APP --> ROUTES
    ROUTES --> MW
    MW --> WAF
    ROUTES --> PUB
    ROUTES --> PRIV
    PUB --> Q
    PRIV --> Q
    SQLC -.->|build tag| Q
    Q --> SQ
    Q --> PG
    PRIV --> RESP
    PRIV --> WOOK
    APP --> MAIL
    APP --> CERT
    PUB --> SEO
```

---

## Make

```bash
make help   # full target list
```

| Group | Target | Description |
|-------|--------|-------------|
| **Setup** | `make setup` | Install all prerequisites (npm + Go deps) — run first |
| **Dev** | `make dev` | Clean cache, rebuild frontends, start server |
| | `make dev-fast` | Start server without full frontend rebuild |
| **Build** | `make build` | sqlc backend (default) |
| | `make build-sqlc` | raw SQL backend (opt-in) |
| | `make build-both` | Both backends side by side |
| | `make build-all` | Build both frontends (admin + site) |
| **Test** | `make test` | All Go tests (SQLite) |
| | `make test-unit` | Unit tests only (fast) |
| | `make test-sqlite` | Integration tests (SQLite) |
| | `make test-postgres` | Integration tests (PostgreSQL, requires `TEST_POSTGRES_DSN`) |
| | `make test-all` | Tests against both SQLite and PostgreSQL |
| **Query tests** | `make test-queries-all` | 4-mode matrix: raw+sqlc × SQLite+PostgreSQL |
| **Frontend** | `make e2e-all` | Playwright E2E tests |
| **sqlc** | `make sqlc-generate` | Generate type-safe query code |
| | `make sqlc-verify` | Verify generated code is not stale |
| **Database** | `make migrate-up` | Run migrations (up) |
| | `make migrate-down` | Run migrations (down) |
| **Docker** | `make docker-build-test` | Build and push test image to ghcr.io |

---

## Database Configuration

**SQLite (default):** zero config, stored at `./lc_base/data.db`.

**PostgreSQL:**

```bash
export MYCART_DB_DRIVER=postgres
export MYCART_DB_DSN='postgres://user:password@host:5432/dure-mycart?sslmode=disable'
./dure-mycart serve
```

**Docker:**

```bash
# Add to prosody-mycart-stack/.env:
# MYCART_DB_DRIVER=postgres
# MYCART_DB_DSN=postgres://...
docker compose up -d
```

---

## sqlc Support

sqlc is the default backend. Raw SQL is available as an opt-in. Both support SQLite + PostgreSQL with identical test coverage.

```bash
make install-sqlc       # Install sqlc code generator
make sqlc-generate      # Generate type-safe code from SQL
make build              # Build with sqlc backend (default)
make build-sqlc         # Build with raw SQL backend (opt-in)
make test-queries-all   # Test all 4 combinations
```

See [./docs/optional_sqlc_support.md](./docs/optional_sqlc_support.md) for adding new queries and PostgreSQL test setup.

---

## XMPP Stack Architecture

The `prosody-mycart-stack/` Docker Compose deployment provides a production-ready 2-container design. See [prosody-mycart-stack/README.md](./prosody-mycart-stack/README.md) for full documentation.

**Services:**
- **prosody-mycart** (merged container): dure-mycart + xmpp-proxy + fail2ban-rs
- **prosody**: XMPP server backend (172.19.0.2 on bridge network)

**Protocol support:**

| Port | Protocol | Description |
|------|----------|-------------|
| `80/tcp` | HTTP | ACME challenges, HTTP redirect |
| `443/tcp` | HTTPS | Web + WebSocket S2S + BOSH |
| `443/udp` | QUIC | XEP-0467 XMPP over QUIC |
| `5222/tcp` | Direct TLS | C2S connections |
| `5223/tcp` | Legacy SSL | Legacy C2S clients |
| `5269/tcp` | Direct TLS | S2S federation |

---

## Fork Hierarchy

| Repository | Branch | Added Features |
|------------|--------|----------------|
| `shurco/mycart` | `main` | • Product variants<br>• Product image ordering |
| `nikescar/mycart` | `main_dure` | • sqlc query layer (default) with raw SQL opt-in<br>• sqlc-generated type-safe queries<br>• SEO (sitemap, robots.txt, llms.txt, ai.txt)<br>• JWT compliance hardening<br>• Enhanced i18n translations |
| `dure-one/dure-mycart` | `main` | • Seller info admin/site pages and API<br>• Responder (workflows, messages) admin/site pages and API<br>• Product taxonomy/category system (Shopify taxonomy + custom)<br>• S3-compatible image storage backend<br>
• Prosody docker-compose integrations<br>• XMPP customer support system |

**sqlc import note:** Generated packages exist only in `dure-one/dure-mycart`. Import paths reference `github.com/dure-one/dure-mycart/internal/queries/sqlcgen/*` while `github.com/shurco/mycart` is imported as a dependency for base types. See commit `199b29c0`.

---

## Development

```bash
# Backend tests
go test ./... -count=1 -race
TEST_DB_DRIVER=postgres TEST_POSTGRES_DSN='postgres://...' go test ./... -count=1 -race

# Frontend
cd web/admin && bun run dev
```

**Documentation:**
- `AGENTS.md` — comprehensive development guide
- `internal/database/AGENTS.md` — database layer architecture
- `migrations/AGENTS.md` — portable SQL migration patterns
