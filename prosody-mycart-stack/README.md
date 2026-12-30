[English](README.md) | [한국어](README.ko.md)

<h1 align="center">
  dure-mycart XMPP Stack
</h1>

<p align="center">
  <a href="../LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License: MIT"></a>
  <a href="https://prosody.im/"><img src="https://img.shields.io/badge/Prosody-13.0-orange?style=for-the-badge&logo=xmpp&logoColor=white" alt="Prosody 13.0"></a>
  <a href="docker-compose.yml"><img src="https://img.shields.io/badge/Docker_Compose-stack-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose"></a>
  <a href="https://xmpp.org/"><img src="https://img.shields.io/badge/XMPP-federated-5cb85c?style=for-the-badge&logo=xmpp&logoColor=white" alt="XMPP"></a>
  <a href="https://xmpp.org/extensions/xep-0468.html"><img src="https://img.shields.io/badge/XEP--0468-S2S_WebSocket-blueviolet?style=for-the-badge" alt="XEP-0468"></a>
</p>

**A production Docker Compose stack combining [Prosody 13.0](https://prosody.im/) XMPP server with [dure-mycart](https://github.com/dure-one/dure-mycart) — HTTP server, [xmpp-proxy](https://github.com/moparisthebest/xmpp-proxy) (QUIC + Direct TLS + STARTTLS), and fail2ban-rs — in a 2-container design.**

<table>
<tr><td><b>TLS termination</b></td><td>xmpp-proxy handles STARTTLS, Direct TLS, QUIC (XEP-0467) and forwards plain TCP with PROXY protocol headers to Prosody.</td></tr>
<tr><td><b>S2S federation</b></td><td>Standard S2S on port 5269 plus optional S2S over WebSocket (XEP-0468) and S2S over BOSH via custom Prosody modules.</td></tr>
<tr><td><b>Certificate validation</b></td><td>All outgoing S2S connections use xmpp-proxy's <code>XmppServerCertVerifier</code> (CA roots + POSH + key pinning). Prosody's <code>s2s_secure_auth=false</code> is safe — validation happens in xmpp-proxy.</td></tr>
<tr><td><b>IP preservation</b></td><td>PROXY protocol v1 from xmpp-proxy to Prosody preserves real client IPs for logging and fail2ban-rs banning.</td></tr>
<tr><td><b>Intrusion prevention</b></td><td>fail2ban-rs monitors Prosody, mycart, and xmpp-proxy logs; bans abusive IPs via nftables.</td></tr>
<tr><td><b>Custom Prosody modules</b></td><td>mod_net_proxy (PROXY protocol), mod_websocket_s2s (XEP-0468), mod_bosh_s2s (S2S over BOSH).</td></tr>
</table>

---

## Architecture

```mermaid
flowchart LR
    subgraph Internet
        C[XMPP Client]
        RS[Remote XMPP Server]
        B[Browser]
    end

    subgraph dure-mycart container
        direction TB
        XP["xmpp-proxy\n(QUIC · Direct TLS · STARTTLS)"]
        MC["mycart / Fiber\n(HTTP · ACME · WebSocket/BOSH proxy)"]
        F2B[fail2ban-rs]
    end

    subgraph prosody container
        P["Prosody 13.0"]
        NP[mod_net_proxy]
        WS[mod_websocket_s2s]
        BS[mod_bosh_s2s]
    end

    C -->|"QUIC 443/udp\nDirect TLS 5222/5223"| XP
    RS -->|"S2S 5269"| XP
    B -->|"HTTP 80 / HTTPS 443"| MC

    XP -->|"PROXY proto\n172.19.0.2:15222 / :15269"| NP
    MC -->|"WebSocket S2S\n/xmpp-s2s-websocket"| WS
    MC -->|"BOSH S2S\n/s2s-bosh"| BS
    MC -->|"BOSH C2S\n/http-bind"| P
    NP --> P
    WS --> P
    BS --> P
```

**Init services** (run once on startup, then exit):

| Service | Job |
|---|---|
| `prosody-modules-init` | Installs community modules |
| `prosody-config-init` | Renders `templates/prosody-proxy.cfg.lua.template` → `generated/proxy.cfg.lua` |
| `xmpp-proxy-config-init` | Renders `templates/xmpp-proxy.toml.template` → `generated/xmpp-proxy.toml` |
| `prosody-permissions-init` | Sets data directory permissions (UID 1000:1000) |

---

## Quick Start

### Pull Images

```bash
docker pull ghcr.io/dure-one/prosody-mycart:latest
docker pull prosodyim/prosody:13.0
```

Image package: https://github.com/dure-one/dure-mycart/pkgs/container/prosody-mycart

### Configure

```bash
cd prosody-mycart-stack
cp .env.example .env
# Edit .env — set XMPP_DOMAIN, MYCART_DOMAIN, XMPP_ADMIN at minimum
```

### Create Data Directories

```bash
export DATA_DIR=/srv/data
sudo mkdir -p ${DATA_DIR}/{prosody,certs,logs,fail2ban,mycart/{lc_base,lc_uploads,lc_digitals}}
sudo chown -R 1000:1000 ${DATA_DIR}
```

### Start

```bash
# Production
docker compose up -d

# Development (build from source)
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build

# Testing (test-tagged image, non-conflicting ports)
MYCART_IMAGE_TAG=test docker compose up -d
```

---

## Multi-Domain Deployment

Run two or more isolated shop instances on separate domains behind a shared Caddy reverse proxy. Each domain gets its own database, admin account, and TLS certificate. A single Prosody instance handles XMPP for all domains.

> **XMPP limitation**: only domain-a binds XMPP ports (5222/5223/5269). Domain-b XMPP requires SNI-based port routing — out of scope for this compose.

### Architecture

```
Internet
  ├─ 80/443/tcp, 443/udp ──► caddy-docker-proxy
  │                            reads Docker labels
  │                            ├─ caddy: shop-a.example.com → mycart-a:8080
  │                            └─ caddy: shop-b.example.com → mycart-b:8080
  │
  ├─ 5222/5223/5269/tcp ──► mycart-a (xmpp-proxy for domain-a)
  │
  └─ [domain-b XMPP needs SNI proxy — out of scope]

cert-sync-a/b: sleep-loop copies caddy_data PEMs → per-domain /certs/
Prosody: single instance, PROSODY_VIRTUAL_HOSTS="shop-a.example.com shop-b.example.com"
```

### Quick Start

```bash
cd prosody-mycart-stack
cp .env.multi.example .env.multi
# Edit .env.multi — set MYCART_DOMAIN_A/B, XMPP_DOMAIN_A/B, DB DSNs, DATA_DIR_A/B

# Create data directories
export DATA_DIR_A=/srv/data/shop-a DATA_DIR_B=/srv/data/shop-b DATA_DIR_PROSODY=/srv/data/prosody
sudo mkdir -p ${DATA_DIR_A}/{certs,logs,fail2ban,mycart/{lc_base,lc_uploads,lc_digitals}}
sudo mkdir -p ${DATA_DIR_B}/{certs,logs,fail2ban,mycart/{lc_base,lc_uploads,lc_digitals}}
sudo mkdir -p ${DATA_DIR_PROSODY}/{prosody,logs/prosody}

# Render Prosody config (uses XMPP_DOMAIN_A as primary domain)
XMPP_DOMAIN_A=shop-a.example.com sh render-multi-prosody-config.sh

# Start
docker compose -f docker-compose.multi.yml --env-file .env.multi up -d
```

### Key Differences from Single-Domain

| Setting | Single-domain | Multi-domain |
|---|---|---|
| Compose file | `docker-compose.yml` | `docker-compose.multi.yml` |
| Env file | `.env` | `.env.multi` |
| TLS | mycart handles ACME | Caddy handles ACME via labels |
| `MYCART_HTTPS_ADDR` | `0.0.0.0:443` | `""` (empty — Caddy owns TLS) |
| Ports 80/443 | bound to `dure-mycart` | bound to `caddy` |
| Domains | one | N (one container per domain) |

### Env Variables (Multi-Domain)

Variables follow the `_A` / `_B` suffix pattern per instance:

| Variable | Description |
|---|---|
| `MYCART_DOMAIN_A` / `_B` | Shop domain (must equal `XMPP_DOMAIN_A/B`) |
| `XMPP_DOMAIN_A` / `_B` | XMPP domain (must equal `MYCART_DOMAIN_A/B`) |
| `MYCART_DB_DRIVER_A` / `_B` | Database driver |
| `MYCART_DB_DSN_A` / `_B` | Database DSN |
| `MYCART_INITIAL_ADMIN_ID_A` / `_B` | Admin email (triggers auto-install on first start) |
| `MYCART_INITIAL_ADMIN_PW_A` / `_B` | Admin password |
| `DATA_DIR_A` / `_B` | Host data directory (certs, uploads, DB) |
| `DATA_DIR_PROSODY` | Shared Prosody data directory |
| `CADDY_ACME_DIR` | ACME directory slug in Caddy cert storage. Change to `acme-staging-v02.api.letsencrypt.org-directory` when using staging |

### Adding a Third Domain

No compose or Caddy config changes required:

```bash
# Start a new instance with its own compose file or extend docker-compose.multi.yml
# with a mycart-c service carrying the right labels:
#   caddy: shop-c.example.com
#   caddy.reverse_proxy: "{{upstreams 8080}}"
# caddy-docker-proxy detects the new labels and hot-reloads Caddy automatically.
# Add shop-c.example.com to PROSODY_VIRTUAL_HOSTS in the Prosody service env.
```

### Operational Commands

```bash
# Logs
docker logs mycart-a
docker logs mycart-b
docker logs caddy-multi

# Caddy cert paths (verify ACME issued correctly)
docker exec caddy-multi ls /data/caddy/certificates/

# Register Prosody admin for domain-b
docker exec prosody-multi prosodyctl register admin shop-b.example.com StrongPW

# Reload Prosody after domain changes
docker exec prosody-multi prosodyctl reload
```

### Security Notes

- `/var/run/docker.sock:ro` grants the `caddy` container root-equivalent host access. Keep the caddy container isolated; never expose its management port.
- `CADDY_ACME_CA` staging env avoids Let's Encrypt rate limits during testing. Set `CADDY_ACME_DIR` to the matching staging directory slug or `cert-sync` will silently fail to find certs.
- Pin `lucaslorentz/caddy-docker-proxy:ci-alpine` to a specific release tag in production (e.g. `2.9.1-alpine`).

---

## Environment Variables

| Variable | Description | Required | Default |
|---|---|---|---|
| `XMPP_DOMAIN` | XMPP server domain | **Yes** | — |
| `MYCART_DOMAIN` | Web domain (must equal `XMPP_DOMAIN`) | **Yes** | — |
| `XMPP_ADMIN` | Admin JID | **Yes** | `admin@${XMPP_DOMAIN}` |
| `MYCART_IMAGE_TAG` | Image tag (`latest`/`test`/SHA) | No | `latest` |
| `DATA_DIR` | Persistent data root | No | `/srv/data` |
| `PROSODY_LOGLEVEL` | Log level (`info`/`debug`) | No | `info` |
| `PROSODY_DEBUG` | Set `true` to force `debug` log level | No | — |
| `PROSODY_RETENTION_DAYS` | MAM message retention days | No | `90` |
| `PROSODY_ALLOW_REGISTRATION` | Enable user self-registration | No | `false` |
| `PROSODY_EXTERNAL_IP` | External IP for DNS checks | No | auto-detected |
| `PROSODY_S2S_STANZA_LIMIT` | S2S stanza size limit (bytes) | No | `512000` |
| `REVERSE_PROXY_BINDINGS` | Additional HTTP proxy routes | No | see `.env.example` |

`XMPP_DOMAIN` and `MYCART_DOMAIN` must match for shared TLS certificate functionality.

---

## Ports

| Port | Protocol | Service | Notes |
|---|---|---|---|
| `80/tcp` | HTTP | dure-mycart | ACME challenges, HTTP redirect |
| `443/udp` | QUIC | dure-mycart (xmpp-proxy) | XEP-0467 XMPP over QUIC |
| `443/tcp` | HTTPS | dure-mycart (mycart) | Web + WebSocket S2S + BOSH |
| `5222/tcp` | Direct TLS | dure-mycart (xmpp-proxy) | C2S connections |
| `5223/tcp` | Legacy SSL | dure-mycart (xmpp-proxy) | Legacy C2S clients |
| `5269/tcp` | Direct TLS | dure-mycart (xmpp-proxy) | S2S federation |

**Internal bridge network (`xmpp-internal`, `172.19.0.0/16`):**

| Address | Service |
|---|---|
| `172.19.0.2:15222` | Prosody C2S with PROXY protocol |
| `172.19.0.2:15269` | Prosody S2S with PROXY protocol |
| `172.19.0.2:5280` | Prosody HTTP (BOSH / WebSocket / admin) |
| `172.19.0.3` | dure-mycart container (xmpp-proxy outgoing on `:15270`) |

---

## Custom Modules

Located in `custom-modules/`, loaded from `/usr/lib/prosody/custom/` inside the Prosody container.

### mod_net_proxy

Implements PROXY protocol v1/v2 for Prosody. Receives connections from xmpp-proxy and injects real client IP into Prosody sessions.

- Configured via `proxy_port_mappings`, `proxy_trusted_proxies`, `proxy_secure_in`, `proxy_out`
- Ports `15222` (C2S) and `15269` (S2S) owned exclusively by this module

### mod_websocket_s2s — XEP-0468

Accepts inbound S2S connections over WebSocket (`wss://domain/xmpp-s2s-websocket`).

- Framing namespace: `urn:ietf:params:xml:ns:xmpp-framing-server` (distinct from C2S XEP-0477)
- Uses `portmanager.get_service("s2s").listener` to hand off to core S2S pipeline
- Safe `<open>` frame conversion via `oc:top_tag()` (no raw attribute concatenation)
- Keepalive via WebSocket ping on `s2s-read-timeout` hook
- Enable: `consider_websocket_s2s_secure = true` (set in template, controlled by `PROSODY_ENABLE_WEBSOCKET`)

### mod_bosh_s2s — S2S over BOSH

Accepts inbound S2S connections over BOSH HTTP (`https://domain/s2s-bosh`). Non-standard — both endpoints must be explicitly configured.

- Uses `s2smanager.new_incoming()`, `jabber:server` namespace, `sends2s` alias
- Fires `s2s-stream-features` (not `stream-features`)
- Server Dialback (XEP-0220) supported via `xmlns:db`
- Enable: `consider_bosh_s2s_secure = true` (set in template, controlled by `PROSODY_ENABLE_BOSH`)

Both S2S WebSocket and BOSH S2S endpoints are advertised in `/.well-known/host-meta` and `/.well-known/host-meta.json`.

---

## Security

### S2S Certificate Validation

**`s2s_secure_auth = false` is correct and safe** in this architecture:

```
Prosody ──plain TCP──▶ xmpp-proxy ──TLS + cert validation──▶ Remote XMPP
        (localhost)                 XmppServerCertVerifier
                                    · CA root validation (webpki)
                                    · Hostname verification
                                    · Optional POSH (XEP-0360)
                                    · Optional key pinning
```

xmpp-proxy performs full certificate validation on all outgoing S2S connections. Prosody never reaches the network directly for outgoing S2S.

### Key Hardening Settings (Applied)

| Setting | Value | Reason |
|---|---|---|
| `proxy_trusted_proxies` | `["172.19.0.3"]` | Narrowed to xmpp-proxy IP only (not entire bridge /12) |
| `allow_registration` | `false` (default) | Prevents spam account creation; enable via env var |
| `s2s_require_encryption` | `false` | xmpp-proxy handles TLS; enabling breaks federation |
| `http_interfaces` | `127.0.0.1, ::1, 172.19.0.2` | HTTP bound to bridge network only, not host |

### fail2ban-rs

Three jails monitor for abuse:

| Jail | Log | Trigger | Threshold |
|---|---|---|---|
| `xmpp-auth` | `/logs/prosody/prosody.log` | `Failed authentication attempt.*from IP:` | 5 / 10 min |
| `mycart-auth` | `/logs/mycart-stderr.log` | `"level":"warn".*"message":"authentication failed` | 5 / 10 min |
| `xmpp-proxy-c2s` | `/logs/xmpp-proxy-stdout.log` | `\[ERROR\].*peer is incompatible\|not enough bytes\|stream ended` | 5 / 10 min |
| `xmpp-proxy-s2s` | `/logs/xmpp-proxy-stdout.log` | Same pattern, S2S context | 10 / 10 min (higher — legitimate failures common) |

Ban time: 1 hour. Backend: nftables.

**Check status:**
```bash
docker exec dure-mycart fail2ban-rs status
docker exec dure-mycart nft list ruleset | grep -A5 fail2ban
```

**Unban an IP:**
```bash
docker exec dure-mycart fail2ban-rs unban <jail-name> <ip>
```

#### Optional: MaxMind GeoIP

```bash
sudo mkdir -p /srv/data/maxmind
# Install geoipupdate and configure /etc/GeoIP.conf, then:
sudo geoipupdate
```

Add to `docker-compose.yml` under `dure-mycart` volumes:
```yaml
- /srv/data/maxmind:/maxmind:ro
```

Uncomment in `dure-mycart/fail2ban-rs-config.toml`:
```toml
[global]
maxmind_asn     = "/maxmind/GeoLite2-ASN.mmdb"
maxmind_country = "/maxmind/GeoLite2-Country.mmdb"
```

---

## Testing

### Test Branch Workflow

Push to the `test` branch → GitHub Actions builds `ghcr.io/dure-one/prosody-mycart:test`.

```bash
# Build test image
git checkout test && git merge main && git push origin test

# Pull and run on server (non-conflicting ports: 8080, 8443, 15222, 15269)
./pull-test-image.sh
```

| Service | Production port | Test port |
|---|---|---|
| HTTP | 80 | 8080 |
| HTTPS | 443 | 8443 |
| XMPP C2S | 5222 | 15222 |
| XMPP S2S | 5269 | 15269 |

Both production and test containers run simultaneously.

---

## S2S Federation Tester

`tools/xmpp-s2s-tester/` — Node.js browser-based tool testing all S2S transport methods:

1. DNS SRV `_xmpp-server._tcp` (RFC 6120)
2. DNS SRV `_xmpps-server._tcp` (XEP-0368 Direct TLS)
3. TCP + STARTTLS
4. Direct TLS
5. `/.well-known/host-meta.json` (XEP-0156)
6. WebSocket S2S (XEP-0468) if endpoint found
7. BOSH S2S if `/s2s-bosh` endpoint found

```bash
cd tools/xmpp-s2s-tester
npm install
npm start
# Open http://localhost:8080
```

---

## Volumes

Configurable via `DATA_DIR` (default: `/srv/data`):

| Path | Contents |
|---|---|
| `${DATA_DIR}/prosody/` | Prosody XMPP database |
| `${DATA_DIR}/certs/` | TLS certificates (shared: Prosody + mycart) |
| `${DATA_DIR}/logs/` | Application logs (prosody, mycart, xmpp-proxy, fail2ban-rs) |
| `${DATA_DIR}/fail2ban/` | fail2ban-rs state |
| `${DATA_DIR}/mycart/lc_base` | mycart SQLite database |
| `${DATA_DIR}/mycart/lc_uploads` | Uploaded files |
| `${DATA_DIR}/mycart/lc_digitals` | Digital product files |

---

## Operational Commands

```bash
# Status
docker compose ps
docker exec prosody prosodyctl status
docker exec dure-mycart fail2ban-rs status

# Logs
docker logs prosody
docker logs dure-mycart
./check-logs.sh
./check-fail2ban.sh

# Reload Prosody config (after template change)
docker exec prosody prosodyctl reload

# Create admin user
docker exec -it prosody prosodyctl adduser admin@example.com

# Listening ports
ss -tnlup | grep -E '5222|5269|80|443'
```
