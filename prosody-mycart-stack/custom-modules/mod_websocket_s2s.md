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

Outbound connections use `certmanager.create_context(from_host, "client", nil, nil, { mode="client", verify="peer", servername=ws_host })`. Certificate validation failure causes the connection to abort before the HTTP upgrade. If `certmanager` is unavailable (dynamic require failure), `fire_error("ssl-unavailable")` is called and BOSH fallback is triggered.

`session.secure = true` is set on upgrade (§4.1), reflecting that the WebSocket transport is TLS. The `consider_websocket_s2s_secure` option overrides this, marking sessions as secure even on plain `ws://` (not recommended in production).

### 6.5 Module scope

`module:set_global()` is called. The `sessions` table is `module:shared("s2s/sessions")` — the same table used by `mod_s2s`, so session lookups in this module see all existing S2S sessions. The endpoint cache (`endpoint_cache`) is a plain Lua table, in-memory only, cleared on module reload.

---

## 7. Security Considerations

| # | Severity | Issue | Status |
|---|---|---|---|
| 1 | High | SSRF via unconstrained WS URL from `host-meta.json` | **Not mitigated.** Only `wss://` scheme is checked; hostname is not validated against the target XMPP domain. A poisoned `host-meta.json` can redirect outbound connections to an arbitrary host. Mitigation: add `bosh_url_valid_for_domain`-equivalent check. |
| 2 | Medium | WS handshake key is non-cryptographic | Acknowledged; per RFC 6455 the key's purpose is anti-caching, not security. `sha1(table_addr .. clock)` has limited entropy. Mitigation: use `prosody.util.random.bytes(16)` for the key. |
| 3 | Medium | `consider_websocket_s2s_secure` overrides TLS | Same risk as `consider_bosh_s2s_secure`. Marks all sessions secure regardless of transport; suppresses dialback downgrade detection. |
| 4 | Medium | Reserved bits not checked on outbound frames | Outbound `handle_outbound_frame` checks RSV bits and closes with 1002. Inbound `validate_frame` also checks. Both paths are covered. |
| 5 | Low | No per-domain connection rate limit | Unlike `mod_bosh_s2s`, there is no `sessions_by_domain` cap. A remote host can open many WS connections consuming file descriptors. |
| 6 | Low | No DNSSEC / DANE (XEP-0375) | TLS peer cert verification is enforced, but DNS responses are not DNSSEC-validated. A DNS hijack combined with a rogue CA cert bypasses protection. |

**SSRF gap vs. mod_bosh_s2s:** `mod_bosh_s2s` validates that the BOSH URL hostname matches the target domain. `mod_websocket_s2s` does not perform equivalent validation. This is an open gap that should be addressed before federation with untrusted peers.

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
| `prosody.util.hashes` | `sha1` for WS handshake key and `Sec-WebSocket-Accept` |
| `prosody.util.encodings` | `base64.encode` for WS key encoding |
| `prosody.util.http` | `contains_token` for subprotocol validation |
| `prosody.util.filters` | `add_filter` for `bytes/in`, `stanzas/out`, `bytes/out` |
| `prosody.util.timer` | `add_task` for TCP close timeout |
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

2. **SSRF gap in endpoint validation.** The `href` from `host-meta.json` is only checked for the `wss://` scheme. The hostname is not validated against the target domain (contrast with `mod_bosh_s2s` which calls `bosh_url_valid_for_domain`). This is an open security issue.

3. **XEP-0468 vs. XEP-0477 framing namespaces.** C2S WebSocket (XEP-0477) uses `urn:ietf:params:xml:ns:xmpp-framing`. S2S WebSocket (XEP-0468) uses `urn:ietf:params:xml:ns:xmpp-framing-server`. The difference is subtle; using the wrong namespace causes `filter_open_close` to pass frames through unconverted, breaking the stream.

4. **Endpoint cache is in-memory only.** `endpoint_cache` is a plain Lua table. It does not survive a module reload and is not shared across worker processes. High-frequency module reloads on a busy server cause repeated `host-meta.json` fetches.

5. **WebSocket key entropy.** The handshake key uses `sha1(table_address + clock)`. On some platforms `tostring({})` returns a constant; `os.clock()` has low resolution. This reduces key uniqueness. The key serves only as an anti-caching measure per RFC 6455 and does not affect session security, but replacing it with `base64(prosody.util.random.bytes(16))` is straightforward.

6. **`session_close` before stream open.** If `session_close` is called while `session.notopen` is true (stream was never opened), it calls `session:open_stream()` before sending the error. This synthesises an empty `<open>` to give the peer a valid stream context in which to receive the error — but the resulting `<open>` has no `id` or `from` attributes, which may confuse strict peers.

---

## 12. Test Scripts

Located in `prosody-mycart-stack/tools/xmpp-s2s-tester/`:

| Script | Purpose |
|---|---|
| `run-s2s-test.mjs` | Full S2S discovery suite: DNS SRV, host-meta, WS S2S connect, framing, BOSH S2S. Driven by `server.js` WebSocket harness on port 8181. |
| `test-dialback-bidi.mjs` | Dialback + XEP-0288 bidi over WebSocket S2S: open session, `<db:result>`, `<bidi/>`, verify no terminate. |
| `test-bidirectional.mjs` | Bidirectional stanza exchange over an authenticated WS S2S session. |
| `run-c2s-s2s-test.mjs` | C2S WebSocket → message → triggers outbound WS S2S from dure.co to getonthe.top. |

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
