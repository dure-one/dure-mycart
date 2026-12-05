# mod_websocket_s2s — S2S over WebSocket

| Field | Value |
|---|---|
| **Module** | `mod_websocket_s2s.lua` |
| **Type** | Experimental (XEP-0468) |
| **Status** | Experimental |
| **Endpoint** | `GET /xmpp-s2s-websocket` (HTTP/1.1 → 101 Upgrade) |
| **Dependencies** | `mod_s2s`, `mod_http` |
| **Prosody** | 13.0+ |

---

## 1. Abstract

`mod_websocket_s2s` enables XMPP server-to-server (S2S) federation over WebSocket, implementing XEP-0468 (XMPP S2S over WebSocket). It provides an **inbound** HTTP endpoint (`/xmpp-s2s-websocket`) that upgrades HTTP/1.1 connections to WebSocket and routes them through the existing `mod_s2s` state machine, and an **outbound** connector that discovers a remote peer's WebSocket endpoint via XEP-0156 (`host-meta.json`), opens a TLS WebSocket connection, and wires it into the S2S session.

When WebSocket discovery fails or the connection is refused, the module fires `s2sout-pre-connect-bosh` as a fallback, allowing `mod_bosh_s2s` to attempt BOSH S2S. If neither transport succeeds, the session closes with `remote-connection-failed`. Standard TCP/STARTTLS S2S is **not** attempted; this module fully overrides `s2sout-pre-connect`.

---

## 2. Requirements

- Accept inbound S2S WebSocket connections and exchange XMPP stanzas over them.
- Implement XEP-0468 stream framing (`<open>` / `<close>`) using the server-specific framing namespace.
- Authenticate remote servers using Server Dialback (XEP-0220) or SASL EXTERNAL.
- Discover outbound WebSocket endpoints via XEP-0156 `host-meta.json`.
- Establish outbound TLS WebSocket connections with peer certificate validation.
- Fall back to BOSH S2S when WebSocket is unavailable.
- Send Ping frames as keepalives on `s2s-read-timeout`.

---

## 3. Glossary

| Term | Definition |
|---|---|
| **XEP-0468 framing** | Replaces `<stream:stream>` / `</stream:stream>` with `<open>` / `<close>` elements bearing `xmlns='urn:ietf:params:xml:ns:xmpp-framing-server'`. The framing elements are not XML stream wrappers; they are WebSocket text frames. |
| **`xmlns_framing`** | `urn:ietf:params:xml:ns:xmpp-framing-server`. S2S-specific. Distinct from C2S framing (`urn:ietf:params:xml:ns:xmpp-framing`, XEP-0477). |
| **`filter_open_close`** | In-module function that converts between XEP-0468 wire framing and the raw `<stream:stream>` / `</stream:stream>` syntax expected by `mod_s2s`. Applied in both `bytes/in` (inbound) and `process_ws_frames` (outbound). |
| **`dbuffer`** | Prosody's dynamic buffer (`prosody.util.dbuffer`). Used to accumulate partial WebSocket frames across multiple `onincoming` calls before attempting to parse complete frames. |
| **WS upgrade** | The HTTP/1.1 `101 Switching Protocols` handshake defined in RFC 6455. The server verifies `Sec-WebSocket-Protocol: xmpp` and returns `Sec-WebSocket-Accept` based on SHA-1 of `Sec-WebSocket-Key` + GUID. |
| **Masked frames** | RFC 6455 §5.1 requires client-to-server frames to be XOR-masked. `build_frame(..., MASK = true)` for outbound (client) frames; inbound server frames are unmasked. |
| **`s2s_listener`** | Prosody's internal `mod_s2s` TCP listener, obtained via `portmanager.get_service("s2s").listener`. Reused for `onconnect`, `register_outgoing`, and `onincoming` to avoid reimplementing the full S2S state machine. |
| **`ws_s2s`** | Session flag (`session.ws_s2s = true`) set on upgrade. Used by `mod_s2s_bidi` and other hooks to identify WebSocket S2S sessions. |

---

## 4. Use Cases

### 4.1 Inbound WebSocket Handshake

A remote server opens the endpoint with an HTTP/1.1 GET request:

```http
GET /xmpp-s2s-websocket HTTP/1.1
Host: dure.co
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
Sec-WebSocket-Protocol: xmpp
Sec-WebSocket-Version: 13
```

The server validates:
1. Method is `GET`.
2. `Sec-WebSocket-Key` header is present.
3. `Sec-WebSocket-Protocol` contains `xmpp`.
4. The S2S listener is available.

On success it returns:

```http
HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
Sec-WebSocket-Protocol: xmpp
```

After upgrade the connection is handed to the S2S listener (`conn:setlistener(listener)`) which creates a session of type `s2sin_unauthed`. Prosody's `bytes/in`, `stanzas/out`, and `bytes/out` filters are installed on the session.

### 4.2 XEP-0468 Stream Open / Close

Instead of a raw `<stream:stream>` XML declaration, XEP-0468 mandates a self-closing `<open>` element as a single WebSocket text frame:

```xml
<!-- Initiator → Receiver (single WS text frame) -->
<open xmlns='urn:ietf:params:xml:ns:xmpp-framing-server'
      to='dure.co'
      from='getonthe.top'
      version='1.0'/>
```

```xml
<!-- Receiver → Initiator -->
<open xmlns='urn:ietf:params:xml:ns:xmpp-framing-server'
      from='dure.co'
      to='getonthe.top'
      id='a3b7c2d1-...'
      version='1.0'/>
```

`filter_open_close` converts each `<open>` to a `<stream:stream ...>` before passing it to `mod_s2s`. The reverse conversion (`</stream:stream>` → `<close xmlns=.../>`) applies on the outbound filter.

Stream close uses a `<close>` frame:

```xml
<close xmlns='urn:ietf:params:xml:ns:xmpp-framing-server'/>
```

`session_close` sends `<stream:error>` (if any) followed by `<close>`, then schedules a TCP close after `s2s_close_timeout` seconds (default 5 s).

### 4.3 Outbound Endpoint Discovery

When `s2sout-pre-connect` fires for a new outbound S2S session, this module:

1. Checks the in-memory `endpoint_cache` for a non-expired entry.
2. If absent or stale, fetches `https://{domain}/.well-known/host-meta.json`.
3. Scans `links` for `rel="urn:xmpp:alt-connections:s2s-websocket"` with `href` starting with `wss://`.
4. Caches the result (`cache_ttl` on success, `cache_negative_ttl` on miss).
5. Calls `connect_s2s_ws_out` with the validated URL, or fires `s2sout-pre-connect-bosh` on miss.

```json
{
  "links": [
    {
      "rel": "urn:xmpp:alt-connections:s2s-websocket",
      "href": "wss://getonthe.top/xmpp-s2s-websocket"
    }
  ]
}
```

**SSRF note:** The only validation applied to `href` is that it starts with `wss://`. The hostname is **not** checked against the target XMPP domain. A poisoned `host-meta.json` could redirect the connection to an arbitrary host as long as it uses the `wss://` scheme. See §7 Security Considerations.

### 4.4 Outbound Connection and Upgrade

`connect_s2s_ws_out` resolves the WebSocket URL and opens a TCP+TLS connection:

1. Parses `ws_host`, `ws_port` (default 443), and `ws_path` from the `wss://` URL.
2. Builds an SSL context via `certmanager.create_context` with `mode="client"` and `verify="peer"`.
3. Connects via `net_connect.connect(basic_resolver, conn_listener)`.
4. On TCP+TLS connect, sends the HTTP/1.1 upgrade request including `Sec-WebSocket-Protocol: xmpp`.
5. Reads the HTTP response; on `101`, marks `upgraded = true`, registers the connection with `s2s_listener.register_outgoing`, installs outbound filters, and calls `session:open_stream`.
6. Any WebSocket frames arriving before the upgrade completion are buffered in `http_buf` and processed after the `\r\n\r\n` boundary.

**WebSocket key generation:**

```lua
local ws_key = base64(sha1(tostring({}) .. tostring(os.clock()), true):sub(1, 16));
```

This generates a 24-character base64 string from 16 bytes of a SHA-1 output. The comment in the source acknowledges this is "non-cryptographic, per RFC 6455 §4.1" — the key's purpose is to prove the connection is intentional, not to provide security.

### 4.5 Ping / Pong Keepalive

On the `s2s-read-timeout` event, the module sends a WebSocket Ping frame to any session that uses `session_open_stream` (i.e., sessions owned by this module):

```lua
session.conn:write(build_frame({ opcode = 0x9, FIN = true }))
```

A Ping (opcode `0x9`) without a payload. The remote peer must respond with a Pong (`0xA`). Both `handle_frame` (inbound) and `handle_outbound_frame` (outbound) handle incoming Pings by echoing a Pong with the same payload.

### 4.6 BOSH Fallback

If WebSocket discovery returns no URL, or if the outbound WebSocket connection fails at any point before or after upgrade:

```lua
if not module:fire_event("s2sout-pre-connect-bosh", event) then
    session:close({ condition = "remote-connection-failed",
                    text = "no S2S transport endpoint" });
end
```

This event is handled by `mod_bosh_s2s` (hooked at priority 90, below WebSocket at 100). If BOSH also has no endpoint, the session closes.

---

## 5. Business Rules

### 5.1 Frame Validation

`validate_frame` enforces RFC 6455 rules before any payload is processed:

| Check | Failure | WS Close Code |
|---|---|---|
| RSV1, RSV2, or RSV3 bit set | `Reserved bits must be zero` | 1002 |
| Data frame payload > `stanza_size_limit` | `Frame too large` | 1009 |
| Control frame not FIN | `Control frames must not be fragmented` | 1002 |
| Control frame payload > 125 bytes | `Control frame too large` | 1002 |

Control frames (opcode ≥ `0x8`) must not be fragmented and must not exceed 125 bytes in payload, per RFC 6455 §5.5.

### 5.2 Frame Masking

| Direction | Masking |
|---|---|
| Outbound (client → server) | `MASK = true` in `build_frame`. RFC 6455 §5.1 requires masking from client. |
| Inbound (server → client) | Server frames must **not** be masked. `build_frame` on server side omits mask. |

### 5.3 `filter_open_close` Conversion

```
Wire (XEP-0468)              mod_s2s expects
─────────────────            ─────────────────────────────────────────
<open xmlns='...framing      <?xml version='1.0'?><stream:stream
  -server' to='…' …/>    →   xmlns='jabber:server'
                              xmlns:stream='…' xmlns:db='…' …>

<close xmlns='…framing       </stream:stream>
  -server'/>             →
```

The filter checks for `xmlns_framing` in the data before parsing (fast path: returns `data` unchanged if the namespace is absent). Only `<open>` and `<close>` are converted; all other elements pass through unmodified.

### 5.4 `s2sout-pre-connect` Priority and Fallback Chain

| Priority | Hook | Transport |
|---|---|---|
| 100 | `mod_websocket_s2s` | WebSocket (wss://) |
| 90 | `mod_bosh_s2s` | BOSH (https://) |
| — | (none fires) | Session closed |

Hooking at priority 100 and returning `true` cancels the default TCP+TLS/STARTTLS S2S attempt. Direct TLS (port 5269) and STARTTLS are never tried for domains that have this module loaded.

### 5.5 Namespace Injection

Before outbound stanzas are serialised, the `stanzas/out` filter at priority `-1000` ensures:

- All stanzas have `xmlns='jabber:server'` if unset.
- Stream-level elements (`stream:*`) carry `xmlns:stream='http://etherx.jabber.org/streams'`.

This runs after all other stanza filters, guaranteeing correct namespace serialisation before the `bytes/out` frame-wrapping filter.

---

## 6. Implementation Notes

### 6.1 Filter chain

Three Prosody session filters are installed on each session (both inbound and outbound):

| Filter | Direction | Transform |
|---|---|---|
| `bytes/in` | Inbound only | WebSocket frame parse + `filter_open_close` → raw XMPP bytes for `mod_s2s` |
| `stanzas/out` | Both | Inject `xmlns='jabber:server'` / `xmlns:stream` on outbound stanzas |
| `bytes/out` | Both | Wrap serialised XMPP bytes into a WebSocket text frame |

For inbound sessions, `bytes/in` replaces the raw byte stream. For outbound sessions the `onincoming` callback in `conn_listener` calls `process_ws_frames` directly (the connection has not been registered with the s2s listener at that point, so the filter chain is not active for inbound bytes).

### 6.2 `dbuffer` and frame reassembly

WebSocket frames may arrive split across multiple TCP segments. `dbuffer.new(frame_buffer_limit, frame_fragment_limit)` accumulates partial frame bytes. `parse_frame(buf)` returns `nil` until a complete frame is buffered. `buf:discard(length)` advances the read pointer after each successful parse.

`frame_buffer_limit` defaults to `2 × stanza_size_limit` (2 MB). `frame_fragment_limit` defaults to 8 continuation frames.

### 6.3 Reuse of `s2s_listener`

Registering each WebSocket connection with the existing `s2s_listener` avoids duplicating the full S2S state machine:

- `listener.onconnect(conn)` creates the `s2sin_unauthed` session and stores it in `sessions[conn]`.
- `listener.register_outgoing(conn, session)` wires up `session.data`, `session.stream`, and `session.thread` for an outbound session.
- `listener.onincoming(conn, data)` feeds converted XMPP bytes into the stream parser.

The WebSocket module installs its own `bytes/in` filter **after** `onconnect`, so the filter sees frame-parsed, framing-converted bytes rather than raw WebSocket wire data.

### 6.4 TLS and Certificate Validation

Outbound connections use `certmanager.create_context(from_host, "client", nil, nil, { mode="client", verify="peer", servername=ws_host })`. Certificate validation failure causes the connection to abort before the HTTP upgrade; BOSH fallback is triggered. `allow_insecure = false` is set on the resolver, so a TLS error hard-aborts rather than downgrading to plaintext. If `certmanager` is unavailable (dynamic require failure), `fire_error("ssl-unavailable")` is called and BOSH fallback is triggered.

`session.secure = true` is set on upgrade (§4.1), reflecting that the WebSocket transport is TLS. The `consider_websocket_s2s_secure` option overrides this, marking sessions as secure even on plain `ws://` (not recommended in production).

### 6.5 Module scope

`module:set_global()` is called. The `sessions` table is `module:shared("s2s/sessions")` — the same table used by `mod_s2s`, so session lookups in this module see all existing S2S sessions. The endpoint cache (`endpoint_cache`) is a plain Lua table, in-memory only, cleared on module reload.

---

## 7. Security Considerations

> Items marked **Fixed** were addressed in the 2026-12 hardening pass. Items marked **Covered** were already handled in the original implementation. Items marked **Documented** are architectural constraints that cannot be fixed in this module alone.

| # | Severity | Issue | Status |
|---|---|---|---|
| 1 | Critical | SSRF via unconstrained WS URL from `host-meta.json` | **Fixed.** `ws_url_valid_for_domain(url, domain)` validates that the WS URL hostname equals or is a subdomain of the target XMPP domain before connecting. |
| 2 | Critical | `consider_websocket_s2s_secure` marks sessions secure unconditionally; Cloudflare→Prosody path is plaintext | **Fixed (warning).** A `module:log("warn", ...)` fires at startup when `consider_websocket_s2s_secure = true`, noting that the internal path must be network-isolated. Architectural fix requires TLS from proxy to Prosody (loopback TLS socket or Cloudflare Tunnel). |
| 3 | Critical | Bidi registration before dialback completes — timing ambiguous | **Mitigated by `mod_s2s_bidi`.** This module sets `session.ws_s2s = true`. Actual `outgoing = true` is deferred to the `s2s-authenticated` event by `mod_s2s_bidi`, not this module. `mod_s2s_bidi` must be loaded. |
| 4 | High | Dialback callback fires `s2sout-pre-connect` WS hook — may loop | **Fixed.** `s2sout-pre-connect` checks `session.db_verify`; if set (dialback verification session), the WS hook returns immediately, forcing TCP 5269 for verification. Cloudflare is not in the dialback path. |
| 5 | High | Verification WS session promoted to `s2sout` without re-authentication | **Documented.** Session promotion reuses the state machine thread wired by `register_outgoing`. Post-auth hooks fire via `s2s-authenticated`; no additional hook is required by this module. |
| 6 | High | `from` in `<open>` is untrusted but treated as identity before dialback | **Documented.** `session.from_host` is unverified until dialback completes. The `mod_s2s` state machine enforces `s2sin_unauthed` state: no stanza delivery or routing occurs on unauthenticated sessions. This module does not bypass that guard. |
| 7 | High | No WebSocket `Origin` header validation | **Fixed.** `handle_request` rejects connections whose `Origin` header matches `^https?://` with HTTP 403. S2S server peers never send browser-style `Origin` headers. |
| 8 | Medium | WS handshake key uses `sha1(table_addr .. clock)` — low entropy | **Fixed.** WS key is now `base64(random.bytes(16))` — 16 cryptographically random bytes, correct per RFC 6455 §4.1. |
| 9 | Medium | No WS keepalive → Cloudflare 100-second idle timeout silently drops session | **Fixed.** A 55-second `add_task` periodic Ping frame is scheduled on both inbound (after session setup) and outbound (after HTTP 101 upgrade) paths. 55 s is below Cloudflare's 100 s idle threshold. |
| 10 | Medium | Double-bidi race: simultaneous outbound from both sides | **Documented.** WS sessions register in `module:shared("s2s/sessions")` — the same table as TCP S2S sessions. Prosody's standard stream-clash resolution (RFC 6120 §4.9.3.14 / XEP-0220 §2.4) applies. |
| 11 | Medium | No WS frame/stanza size limit | **Covered (original).** `validate_frame(frame, stanza_size_limit)` enforces the per-frame payload limit. `stanza_size_limit` defaults to 1 MB; configurable via `s2s_stanza_size_limit`. |
| 12 | Medium | Reserved bits not checked on outbound frames | **Covered (original).** Both `validate_frame` (inbound) and `handle_outbound_frame` (outbound) check RSV1/RSV2/RSV3 and close with WS 1002. |
| 13 | Low | No per-domain connection rate limit | **Fixed (IP-based).** Per-IP cap (`s2s_ws_max_sessions_per_host`, default 5) enforced at HTTP upgrade time. Returns HTTP 429. Note: cap is by remote IP, not XMPP domain — domain is not known until the `<open>` frame arrives post-upgrade. **Cloudflare caveat**: behind Cloudflare orange-cloud, `request.ip` is a Cloudflare edge IP, not the real client IP. The cap is shared across all real clients using the same edge. `mod_net_proxy` with PROXY protocol is required for the cap to be meaningful. |
| 14 | Low | No DNSSEC / DANE (XEP-0375) | **Acknowledged, out of scope.** TLS peer cert verification is enforced. DNSSEC validation requires platform-level resolver support. |
| 15 | Low | Non-standard `xmpp-framing-server` namespace | **Intentional.** XEP-0468 (Experimental) does not finalize the S2S framing namespace. `urn:ietf:params:xml:ns:xmpp-framing-server` distinguishes S2S framing from C2S framing (`urn:ietf:params:xml:ns:xmpp-framing`, XEP-0477). Third-party implementations following a different draft may need configuration. |
| W1 | High | `allow_insecure = true` on outbound TLS — cert failure may allow plaintext fallback | **Fixed.** Changed to `allow_insecure = false`. Outbound `net_connect.connect` now aborts if TLS cert verification fails; BOSH fallback is triggered instead of proceeding on a potentially downgraded connection. |

---

## 8. Configuration

| Option | Type | Default | Description |
|---|---|---|---|
| `s2s_stanza_size_limit` | integer | `1048576` bytes (1 MB) | Maximum payload size for a single WebSocket text frame |
| `websocket_frame_buffer_limit` | integer | `2 × stanza_size_limit` | `dbuffer` capacity for incomplete frame accumulation |
| `websocket_frame_fragment_limit` | integer | `8` | Maximum continuation frames before aborting |
| `s2s_close_timeout` | period | `5` s | Grace period after sending `<close>` before TCP close |
| `consider_websocket_s2s_secure` | boolean | `false` | Mark WS S2S sessions secure regardless of transport TLS state |
| `s2s_ws_cache_ttl` | integer | `3600` s | Positive endpoint cache TTL |
| `s2s_ws_cache_negative_ttl` | integer | `600` s | Negative endpoint cache TTL |
| `s2s_ws_max_sessions_per_host` | integer | `5` | Maximum concurrent WS S2S connections from a single remote IP; excess returns HTTP 429 |

---

## 9. Dependencies

### 9.1 Prosody core modules

| Module | Role |
|---|---|
| `prosody.core.portmanager` | Obtain `s2s_listener` via `get_service("s2s")` |
| `prosody.core.certmanager` | Build TLS client SSL context for outbound connections |
| `prosody.core.s2smanager` | (via `s2s_listener`) Session creation, destruction |
| `prosody.util.stanza` | Stanza construction for `<open>`, `<close>`, `<stream:error>` |
| `prosody.util.xml` | `parse` for `filter_open_close` framing conversion |
| `prosody.util.hashes` | `sha1` for `Sec-WebSocket-Accept` only (WS handshake key now uses `random.bytes`) |
| `prosody.util.random` | `bytes(16)` for cryptographically random WS handshake key |
| `prosody.util.encodings` | `base64.encode` for WS key encoding |
| `prosody.util.http` | `contains_token` for subprotocol validation |
| `prosody.util.filters` | `add_filter` for `bytes/in`, `stanzas/out`, `bytes/out` |
| `prosody.util.timer` | `add_task` for TCP close timeout and 55 s keepalive pings |
| `prosody.util.dbuffer` | Streaming frame buffer for partial frame reassembly |
| `prosody.net.http` | Outbound HTTPS request for `host-meta.json` |
| `prosody.net.connect` | TCP+TLS dial for outbound WS |
| `prosody.net.resolvers.basic` | DNS resolver for outbound connection |
| `prosody.net.websocket.frames` | `parse_frame`, `build_frame`, `build_close` |
| `prosody.util.json` | Decode `host-meta.json` |

### 9.2 External

| Library | Version | Role |
|---|---|---|
| LuaSec | ≥ 1.0 | TLS for outbound WebSocket connections |
| LuaExpat | ≥ 1.3 | XML parse for `filter_open_close` |

### 9.3 Prosody plugin dependencies

```lua
module:depends("s2s");   -- required for s2s_listener and session management
module:depends("http");  -- required to register /xmpp-s2s-websocket HTTP route
```

---

## 10. Deployment

### 10.1 Endpoint

The module registers `GET /xmpp-s2s-websocket` via `module:provides("http", ...)`. With the default Prosody HTTP prefix the full URL is `wss://dure.co/xmpp-s2s-websocket`.

Advertise it in `/.well-known/host-meta.json`:

```json
{
  "links": [
    {
      "rel": "urn:xmpp:alt-connections:s2s-websocket",
      "href": "wss://dure.co/xmpp-s2s-websocket"
    },
    {
      "rel": "urn:xmpp:alt-connections:s2s-xbosh",
      "href": "https://dure.co/s2s-bosh"
    }
  ]
}
```

Listing both WebSocket and BOSH ensures the fallback chain functions correctly.

### 10.2 Docker Compose (dure-mycart stack)

Same three-container architecture as `mod_bosh_s2s`. The WebSocket S2S endpoint is exposed through the same HTTPS terminator as the C2S WebSocket and BOSH endpoints. `xmpp-proxy` handles QUIC (XEP-0467) on 443/udp; standard WebSocket S2S arrives on the dure-mycart HTTP container on port 80 and is TLS-terminated by the reverse proxy.

Custom modules bind-mounted read-only:

```yaml
volumes:
  - ./custom-modules:/usr/lib/prosody/custom:ro
```

### 10.3 Reverse Proxy

The WebSocket upgrade (`101`) must pass through the reverse proxy unmodified. Required headers: `Upgrade: websocket`, `Connection: Upgrade`, `Sec-WebSocket-Accept`. The proxy must not buffer the connection or set a response timeout that would kill the persistent WebSocket.

`session.secure = true` is set on upgrade because `request.secure` reflects the TLS state of the connection to the reverse proxy. If the proxy terminates TLS and connects to Prosody on plain HTTP, `consider_websocket_s2s_secure = true` must be set.

---

## 11. Caveats

1. **No TCP/STARTTLS S2S fallback.** The `s2sout-pre-connect` hook returns `true` unconditionally, cancelling the default TCP dial. If neither WebSocket nor BOSH S2S endpoints are found, the session fails. Add `mod_s2s` as the final fallback if direct TLS federation is needed.

2. **SSRF gap in endpoint validation — Fixed.** `ws_url_valid_for_domain(url, domain)` now validates that the WS URL hostname equals or is a subdomain of the target XMPP domain. A poisoned `host-meta.json` cannot redirect to arbitrary hosts.

3. **XEP-0468 vs. XEP-0477 framing namespaces.** C2S WebSocket (XEP-0477) uses `urn:ietf:params:xml:ns:xmpp-framing`. S2S WebSocket (XEP-0468) uses `urn:ietf:params:xml:ns:xmpp-framing-server`. The difference is subtle; using the wrong namespace causes `filter_open_close` to pass frames through unconverted, breaking the stream.

4. **Endpoint cache is in-memory only.** `endpoint_cache` is a plain Lua table. It does not survive a module reload and is not shared across worker processes. High-frequency module reloads on a busy server cause repeated `host-meta.json` fetches.

5. **WebSocket key entropy — Fixed.** The handshake key is now `base64(prosody.util.random.bytes(16))` — 16 cryptographically random bytes. Per RFC 6455 the key is an anti-caching measure, not a security primitive.

6. **`session_close` before stream open.** If `session_close` is called while `session.notopen` is true (stream was never opened), it calls `session:open_stream()` before sending the error. This synthesises an empty `<open>` to give the peer a valid stream context in which to receive the error — but the resulting `<open>` has no `id` or `from` attributes, which may confuse strict peers.

7. **Cloudflare TLS trust boundary.** `consider_websocket_s2s_secure = true` marks sessions secure even when the proxy→Prosody path is plaintext. A startup warning is logged. To eliminate the trust gap, configure TLS from the proxy to Prosody (loopback TLS socket or Cloudflare Tunnel), or ensure the internal network segment is unroutable from outside the host.

8. **Dialback verification uses TCP 5269, not WebSocket.** Sessions with `session.db_verify` set (created by `mod_dialback` for verification) are skipped by the `s2sout-pre-connect` WS hook and fall through to the standard TCP+STARTTLS path. Cloudflare is not in the dialback verification path.

9. **Per-IP cap, not per-domain.** The `s2s_ws_max_sessions_per_host` cap is enforced at HTTP upgrade time against `request.ip`. The XMPP domain is not known until the `<open>` frame arrives post-upgrade. An attacker with multiple IPs can bypass the cap; the cap primarily guards against single-IP exhaustion attacks.

---

## 12. Test Scripts

Located in `prosody-mycart-stack/tools/xmpp-s2s-tester/`:

| Script | Purpose |
|---|---|
| `run-s2s-test.mjs` | Full S2S discovery suite: DNS SRV, host-meta, WS S2S connect, framing, BOSH S2S. Driven by `server.js` WebSocket harness on port 8181. |
| `test-dialback-bidi.mjs` | Dialback + XEP-0288 bidi over WebSocket S2S: open session, `<db:result>`, `<bidi/>`, verify no terminate. |
| `test-bidirectional.mjs` | Bidirectional stanza exchange over an authenticated WS S2S session. |
| `run-c2s-s2s-test.mjs` | C2S WebSocket → message → triggers outbound WS S2S from dure.co to getonthe.top. |
| `test-ws-s2s-security.mjs` | WS S2S security assertions: SSRF logic (local), Origin rejection, rate limit, RSV bits, frame size, upgrade acceptance. Run with `--local-only` for logic tests only. |

**Run against a live server:**

```bash
# Full discovery + WS S2S test (via server.js harness)
cd prosody-mycart-stack/tools/xmpp-s2s-tester
node server.js &
node run-s2s-test.mjs

# Dialback + bidi via tunnel
ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
node test-dialback-bidi.mjs --bosh-url ws://localhost:15280/xmpp-s2s-websocket \
  --from-domain getonthe.top --to-domain dure.co
```

---

## 13. References

| Ref | XEP / RFC | Title | Role in module |
|---|---|---|---|
| [XEP-0468] | 0468 | XMPP S2S over WebSocket | Framing namespace (`urn:ietf:params:xml:ns:xmpp-framing-server`), `<open>`/`<close>`, discovery relation |
| [XEP-0477] | 0477 | XMPP over WebSocket (C2S) | C2S framing namespace; explicitly **not** used here (different ns) |
| [XEP-0156] | 0156 | Discovering Alternative XMPP Connection Methods | `host-meta.json` discovery; `urn:xmpp:alt-connections:s2s-websocket` relation |
| [XEP-0220] | 0220 | Server Dialback | Authentication; handled by `mod_s2s` / `mod_dialback` after framing conversion |
| [XEP-0288] | 0288 | Bidirectional Server-to-Server Connections | `session.ws_s2s = true` flag; `<bidi/>` handled by `mod_s2s_bidi` |
| [XEP-0375] | 0375 | XML Patterns | DNSSEC/DANE recommendation; not implemented |
| [XEP-0467] | 0467 | XMPP over QUIC | Used by `xmpp-proxy` in this stack for port 443; not used by this module |
| [RFC 6455] | — | The WebSocket Protocol | Frame format, masking, opcodes, Ping/Pong, upgrade handshake, RSV bit rules |
| [RFC 7692] | — | WebSocket Per-Message Compression | Explicitly disallowed: RSV1 must be zero; `websocket_frame_fragment_limit` guards fragmentation |
| [RFC 6120] | — | XMPP Core | `<stream:stream>` semantics, stream error conditions; fed to `mod_s2s` after framing conversion |
