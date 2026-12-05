# mod_bosh_s2s — S2S over BOSH

| Field | Value |
|---|---|
| **Module** | `mod_bosh_s2s.lua` |
| **Type** | Non-standard extension |
| **Status** | Experimental |
| **Endpoint** | `POST /s2s-bosh` |
| **Dependencies** | `mod_s2s`, `mod_http` |
| **Prosody** | 13.0+ |

---

## 1. Abstract

`mod_bosh_s2s` enables XMPP server-to-server (S2S) federation over HTTP long-polling (BOSH), adapting XEP-0124 (BOSH) and XEP-0206 (XMPP Over BOSH) for the `jabber:server` stream namespace. It provides both an **inbound** HTTP endpoint (`/s2s-bosh`) that accepts S2S connections from remote peers, and an **outbound** polling loop that connects to a remote peer's `/s2s-bosh` endpoint discovered via XEP-0156 (`host-meta.json`).

This module is a **non-standard extension**. Neither the endpoint nor the discovery relation (`urn:xmpp:alt-connections:s2s-xbosh`) is defined in any published XEP. Both endpoints must be explicitly configured for federation to work. Authentication uses XEP-0220 Server Dialback; SASL EXTERNAL is accepted only when the reverse proxy forwards verified TLS client certificates.

---

## 2. Requirements

- Accept BOSH S2S session requests from remote XMPP servers.
- Authenticate remote servers using Server Dialback (XEP-0220).
- Support bidirectional stream reuse via XEP-0288 (`<bidi/>`), deferred until authentication completes.
- Discover outbound BOSH endpoints via XEP-0156 `host-meta.json` with SSRF protection.
- Operate as a fallback when WebSocket S2S (`mod_websocket_s2s`) is unavailable.
- Enforce per-domain session caps and RID overflow protection.

---

## 3. Glossary

| Term | Definition |
|---|---|
| **BOSH** | Bidirectional-streams Over Synchronous HTTP (XEP-0124). Long-polling transport. |
| **sid** | BOSH session identifier. Assigned by the server on session creation. Used as the lookup key in every subsequent request. |
| **authid** | XMPP stream ID returned in the first `<body>` response. Used as the shared secret input in XEP-0220 dialback key HMAC. Must differ from `sid`. |
| **rid** | Request ID. Monotonically increasing uint32 per session. The server rejects out-of-sequence requests and replays cached responses for retransmits. |
| **hold** | Maximum number of HTTP requests the server holds open simultaneously (always 1 for S2S). |
| **wait** | Maximum seconds the server holds a request before responding empty. |
| **fake\_conn** | An in-process table that satisfies Prosody's `net.server` connection interface. Routes outbound S2S writes through the BOSH HTTP polling loop instead of a TCP socket. |
| **s2sin\_unauthed** | Session type while dialback is pending. Stanzas are dispatched but `outgoing` routing is not granted. |
| **bidi** | XEP-0288 bidirectional stream feature. Allows the inbound connection to also carry outbound stanzas after authentication. |

---

## 4. Use Cases

### 4.1 Inbound S2S BOSH Session

A remote server opens a BOSH session by POSTing to `/s2s-bosh` without a `sid`:

```xml
<!-- Request -->
<body xmlns='http://jabber.org/protocol/httpbind'
      xmlns:xmpp='urn:xmpp:xbosh'
      to='dure.co'
      from='getonthe.top'
      rid='1734567000'
      wait='60'
      hold='1'
      xmpp:version='1.0'/>
```

The server creates an S2S session, assigns a `sid` and a separate `authid` (stream ID), then responds with stream features:

```xml
<!-- Response -->
<body xmlns='http://jabber.org/protocol/httpbind'
      xmlns:xmpp='urn:xmpp:xbosh'
      xmlns:stream='http://etherx.jabber.org/streams'
      xmlns:db='jabber:server:dialback'
      sid='c7933ec7-5e34-479f-9438-b4a9b9b2a0e8'
      authid='5545c3d6-ee01-4580-9caf-873eb4ddb02a'
      from='dure.co'
      wait='60'
      hold='1'
      requests='2'
      ver='1.6'
      inactivity='60'
      polling='5'
      secure='true'
      xmpp:version='1.0'>
  <stream:features xmlns='jabber:server'>
    <dialback xmlns='urn:xmpp:features:dialback'/>
    <bidi xmlns='urn:xmpp:features:bidi'/>
  </stream:features>
</body>
```

**Key properties of this response:**
- `sid` ≠ `authid`. The `authid` is the stream ID used as HMAC input in XEP-0220. Separating them prevents an observer who reads the BOSH body from pre-computing dialback keys.
- `secure` reflects the actual transport TLS state. It is `true` only when the HTTP layer is TLS-terminated.
- SASL EXTERNAL is **not** offered unless the reverse proxy provides a verified TLS client certificate.

### 4.2 Server Dialback (XEP-0220)

After the session is opened, the remote server sends a `<db:result>` using `authid` as the stream ID:

```xml
<!-- rid+1 request -->
<body xmlns='http://jabber.org/protocol/httpbind'
      sid='c7933ec7-5e34-479f-9438-b4a9b9b2a0e8'
      rid='1734567001'>
  <db:result xmlns:db='jabber:server:dialback'
             from='getonthe.top' to='dure.co'>
    <!-- HMAC-SHA256(concat(remote_streamid, to, from), secret) -->
    4b3c2a1f...
  </db:result>
</body>
```

`dure.co` opens a verification callback connection to `getonthe.top` and sends `<db:verify>`. Once verified, the session type advances from `s2sin_unauthed` to `s2sin`.

### 4.3 Bidirectional Stream Reuse (XEP-0288)

The remote server may send `<bidi/>` to request outgoing routing on the same connection:

```xml
<body xmlns='http://jabber.org/protocol/httpbind'
      sid='c7933ec7...' rid='1734567002'>
  <bidi xmlns='urn:xmpp:bidi'/>
</body>
```

**Deferral rule:** `<bidi/>` is accepted but its effect is **deferred** while `session.type == "s2sin_unauthed"`. The flag `session._bidi_pending = true` is set. When the `s2s-authenticated` event fires, the deferred `<bidi/>` is replayed, granting `session.outgoing = true`. This prevents an unauthenticated peer from obtaining outbound routing rights.

### 4.4 Outbound BOSH S2S Discovery

When `mod_websocket_s2s` fires `s2sout-pre-connect-bosh`, this module:

1. Checks the in-memory endpoint cache (`bosh_endpoint_cache`).
2. If stale or absent, fetches `https://{domain}/.well-known/host-meta.json` via HTTPS.
3. Parses the JSON for a link with `rel="urn:xmpp:alt-connections:s2s-xbosh"`.
4. Validates the `href` hostname against the target domain (SSRF guard).
5. Calls `connect_s2s_bosh_out` with the validated URL.

```json
// Example host-meta.json
{
  "links": [
    {
      "rel": "urn:xmpp:alt-connections:s2s-xbosh",
      "href": "https://getonthe.top/s2s-bosh"
    }
  ]
}
```

Negative cache TTL (default 600 s) prevents hammering domains that do not advertise BOSH S2S.

### 4.5 Outbound Session Open

`connect_s2s_bosh_out` opens a BOSH session to the remote peer:

```xml
<!-- POST https://getonthe.top/s2s-bosh -->
<body xmlns='http://jabber.org/protocol/httpbind'
      xmlns:xmpp='urn:xmpp:xbosh'
      to='getonthe.top'
      from='dure.co'
      rid='2748193456'
      wait='5'
      hold='1'
      xmpp:version='1.0'/>
```

`rid` is seeded from `prosody.util.random.bytes(4)` unpacked as a big-endian uint32. This distributes seeds uniformly across the full 32-bit range, preventing predictable RID sequences.

The response `<body>` from the remote server contains `<stream:features>`. This module synthesises a `<stream:stream>` opener and feeds it together with the features into the existing `mod_s2s` stream parser via `listener.onincoming(fake_conn, stream_xml)`. The `mod_s2s` state machine then handles dialback and stanza routing without modification.

### 4.6 Outbound Polling Loop

After the session is opened, `schedule_poll` queues a 500 ms timer. On each timer fire, `do_poll` POSTs any buffered outbound stanzas (or an empty body) to the remote BOSH endpoint:

```xml
<!-- Poll with queued stanza -->
<body xmlns='http://jabber.org/protocol/httpbind'
      sid='ddfa74b2-222e-4961-82e0-55be07f24a88'
      rid='2748193457'>
  <message xmlns='jabber:server' to='user@getonthe.top' .../>
</body>
```

The HTTP response body is parsed with `prosody.util.xml.parse` (LuaExpat). Child elements are extracted and fed back into the stream parser for processing by `mod_s2s`.

---

## 5. Business Rules

### 5.1 RID Ordering

- The server accepts only `rid == session.rid + 1`. All other values are handled as follows:

| `rid - session.rid` | Behaviour |
|---|---|
| `1` | Normal; advance `session.rid` |
| `0` | Retransmit: ignore stanzas, return cached response |
| `2` | Deferred request: buffer stanzas, process after current request completes |
| `< 0` or `> 2` | Terminate with `item-not-found` |

- When `rid >= 0xFFFFFFFF` (inbound) or before incrementing past `0xFFFFFFFF` (outbound), the session is closed cleanly with `undefined-condition` to prevent integer overflow and replay windows.

### 5.2 Inactivity Timeout

When all held HTTP requests for a session are destroyed without a new request arriving, an inactivity timer is started. If no new request arrives within `bosh_s2s_max_inactivity` seconds (default 60 s), `session_timeout` calls `s2smanager.destroy_session`.

### 5.3 Per-Domain Session Cap

At session creation, `sessions_by_domain[from_host]` is incremented. If the count reaches `bosh_s2s_max_sessions_per_domain` (default 5) before a new session is created, the new request is rejected with `policy-violation` terminate body. The counter is decremented in `bosh_close_stream`.

Counter decrement is guarded by `_bosh_domain_decremented` on the session. `bosh_close_stream` sets this flag before decrementing; the `s2s-destroyed` hook checks it, so both paths can fire without double-decrementing.

### 5.4 Hold and Buffering

`BOSH_HOLD = 1`: only one HTTP request is held open at a time. Outgoing stanzas are queued in `session.send_buffer`. On each incoming POST the buffer is flushed into the held request and the response is sent. If no request is held, stanzas remain buffered until the next POST.

`BOSH_MAX_REQUESTS = 2`: two requests may be in-flight simultaneously (one held, one in-transit). If more arrive they are drained with the current buffer.

### 5.5 Idle Timeout (Outbound)

The outbound polling loop tracks the last successful poll with a timer (`s2s_bosh_idle_timeout`, default 300 s). If no successful poll response is received within that window, the session is closed with `connection-timeout`. The timer resets after every successful `do_poll` callback.

---

## 6. Implementation Notes

### 6.1 fake\_conn abstraction

Prosody's `mod_s2s` state machine is designed around TCP connections. `connect_s2s_bosh_out` injects a `fake_conn` table that:

- Satisfies `net.server` connection interface (`write`, `ip`, `ssl`, `close`).
- Routes `close()` to send a `type='terminate'` BOSH body.
- Returns `nil` from `ssl()` so the TLS state derives from the HTTP transport.

`listener.register_outgoing(fake_conn, session)` wires up `session.data`, `session.stream`, and `session.thread` exactly as a real TCP S2S session. The override of `session.sends2s` then redirects writes into the outbound BOSH buffer.

### 6.2 Stream namespace

BOSH S2S uses `xmlns='jabber:server'` as the default stanza namespace, not `jabber:client`. The `stream_callbacks` table sets `default_ns = xmlns_server`. Outbound stanzas that lack an explicit `xmlns` attribute have `jabber:server` injected before serialisation.

### 6.3 Outbound stream synthesis

The initial BOSH session response does not contain a `<stream:stream>` opener (BOSH abstracts the stream). The outbound code synthesises one:

```lua
local stream_xml = "<stream:stream"
    .. " from='" .. resp_from .. "'"
    .. " to='"   .. from .. "'"
    .. " xmlns='jabber:server'"
    .. " xmlns:stream='http://etherx.jabber.org/streams'"
    .. " id='" .. sid .. "'"
    .. " version='1.0'>"
    .. body_content
```

This feeds the `mod_s2s` state machine as if a real TCP stream had opened, using the BOSH `sid` as the XMPP stream ID. `mod_s2s` then drives dialback and stanza routing normally.

### 6.4 Module scope

`module:set_global()` is called at the top. The `sessions` and `sessions_by_domain` tables are stored via `module:shared()` and survive module reloads within the same Prosody process. The HTTP route and hooks are registered per virtual host in `module.add_host`.

### 6.5 Fallback role

`s2sout-pre-connect-bosh` is hooked at priority 90, **below** the WebSocket hook (priority 100). BOSH is therefore the fallback: if `mod_websocket_s2s` succeeds, `s2sout-pre-connect-bosh` is never reached. If WebSocket S2S fails (no endpoint in `host-meta.json`, TCP error), `mod_websocket_s2s` fires this event as a fallback signal.

---

## 7. Security Considerations

> Items marked **Fixed** were addressed in the 2026-12 hardening pass. Items marked **Covered** were already handled in the original implementation. Items marked **Documented** are architectural constraints that cannot be fixed in this module alone.

| # | Severity | Issue | Status |
|---|---|---|---|
| 1 | Critical | SSRF via unconstrained BOSH URL from `host-meta.json` | **Fixed.** `bosh_url_valid_for_domain(url, domain)` validates that the BOSH URL hostname equals or is a subdomain of the target XMPP domain and requires HTTPS; plain-HTTP URLs are rejected. |
| 2 | Critical | `session.outgoing` granted before dialback completes | **Fixed.** `<bidi/>` received on `s2sin_unauthed` sets `session._bidi_pending` only; `outgoing = true` is replayed in the `s2s-authenticated` hook after dialback completes. |
| 3 | Critical | `authid == sid` leaks dialback HMAC input | **Fixed.** `authid` is an independent `new_uuid()` call; `session.streamid = authid`; dialback key derivation uses `authid`, not `sid`. |
| 4 | High | `secure=true` unconditional (`consider_bosh_s2s_secure`) | **Fixed (warning).** `body_attr.secure` is `(consider_bosh_s2s_secure or request.secure) and "true" or nil`; sessions are only marked secure when the HTTP request itself is TLS or the flag is explicitly set. Setting `consider_bosh_s2s_secure = true` requires the proxy→Prosody path to be network-isolated. |
| 5 | High | Dialback callback origin unbound | **Documented.** Origin binding for `<db:verify>` is a `mod_dialback` responsibility; not addressed in this module. A parallel S2S connection from a different IP could inject a spoofed `<db:verify type='valid'>`. |
| 6 | High | Host-meta HTTPS TLS validation unspecified | **Documented.** `bosh_url_valid_for_domain` enforces the HTTPS scheme. TLS certificate validation for outbound `net.http` requests depends on Prosody's LuaSec configuration. DNSSEC/DANE (XEP-0375) is not implemented. |
| 7 | Medium | Predictable RID seed | **Fixed.** RID seed is `string.unpack(">I4", random.bytes(4))` — 32-bit cryptographically uniform random value. |
| 8 | Medium | RID overflow unhandled | **Fixed.** Inbound and outbound paths terminate with `undefined-condition` when `rid >= 0xFFFFFFFF`. |
| 9 | Medium | No per-domain session cap | **Fixed.** `sessions_by_domain` cap enforced unconditionally at session creation. Sessions without `from` are rejected with `improper-addressing` before the cap check (see #B1). Counter decrement is guarded by `_bosh_domain_decremented` in both `bosh_close_stream` and the `s2s-destroyed` hook to prevent double-decrement. |
| 10 | Low | Outbound polling loop unbounded | **Fixed.** `s2s_bosh_idle_timeout` (default 300 s) bounds the polling loop; session closes with `connection-timeout` on expiry. |
| 11 | Low | No BOSH request deduplication policy | **Fixed.** `session.bosh_responses` LRU cache (capacity `BOSH_HOLD + 1 = 2`) replays the cached response body on duplicate RID. |
| B1 | High | Missing `from` bypasses per-domain session cap — unlimited sessions from one attacker | **Fixed.** Sessions without `from` are now rejected with `improper-addressing` before the domain cap check. The cap check is no longer guarded by `if from_host ~= ""`. |
| B2 | High | SSRF via HTTP redirect in `discover_s2s_bosh` — `bosh_url_valid_for_domain` validates initial URL but not redirect targets | **Fixed.** `max_redirects = 0` passed to `http.request`; redirects in `host-meta.json` discovery are rejected. |
| B3 | Medium | `sessions_by_domain` counter leaked on inactivity timeout — `session_timeout` calls `s2smanager.destroy_session` directly, bypassing `bosh_close_stream` | **Fixed.** `s2s-destroyed` hook decrements the counter unconditionally. `_bosh_domain_decremented` guard prevents double-decrement when `bosh_close_stream` fires first. |
| B4 | High | `xmpp:restart` ignored — Prosody expat expands `xmlns:xmpp='urn:xmpp:xbosh'` attributes to `NS\1local` form; checking `attr["xmpp:restart"]` never matched, leaving the held request until `bosh_wait` expires (Cloudflare returns HTTP 500 at ~30 s) | **Fixed.** Check `attr[xmlns_xbosh .. "\1restart"]`; when matched, set `session.notopen = true` before the features block so features are sent immediately (measured < 500 ms). |
| B5 | Medium | Finished requests remained in `session.requests` after synchronous flush — `request:send()` calls `on_destroy_request` synchronously; a finished entry at `r[1]` caused `#r > BOSH_HOLD` for the next POST, triggering `rawsend("")` on a finished response (Lua error → HTTP 500) | **Fixed.** Prune finished entries (`r[i].finished`) in both `handle_POST` and `rawsend` before the hold-count check. |
| B6 | Medium | `session:close()` called on a potentially-nil session in the `s2sout-pre-connect-bosh` callback — the s2sout session may be destroyed (async DNS failure for unknown domains) before the BOSH discovery callback fires | **Fixed.** Use `safe_close_bosh` (identical to the standalone hook's `safe_close`): check `session.close` first; fall back to `s2smanager.destroy_session`. |

**Known gaps:**

- **Issue 5**: Dialback callback origin binding is not enforced at the BOSH layer. Mitigation requires binding `<db:verify>` exchanges to their originating session, which is a `mod_dialback` responsibility.
- **Issue 6**: `net.http` HTTPS requests validate TLS certificates if LuaSec is configured correctly. DNSSEC/DANE (XEP-0375) is not implemented.
- **Cache poisoning via transient DNS**: `bosh_endpoint_cache` TTL is 3600 s. A DNS hijack during discovery poisons outbound connections for up to 1 hour. Mitigation: DNSSEC on the target domain.

---

## 8. Configuration

All options are set in `prosody.cfg.lua` or a virtual host config file.

| Option | Type | Default | Description |
|---|---|---|---|
| `bosh_s2s_max_inactivity` | period | `60` s | Inactivity timeout before session is destroyed |
| `bosh_s2s_max_polling` | period | `5` s | Minimum polling interval reported to client |
| `bosh_s2s_max_wait` | period | `120` s | Maximum `wait` value accepted from client |
| `consider_bosh_s2s_secure` | boolean | `false` | Mark all BOSH S2S sessions as TLS-secure regardless of transport |
| `s2s_stanza_size_limit` | integer | `512000` bytes | Maximum stanza size for unauthed sessions |
| `s2s_max_child_elements` | integer | `25000` | Maximum child elements per BOSH body |
| `bosh_s2s_max_sessions_per_domain` | integer | `5` | Per-domain concurrent session cap |
| `s2s_bosh_idle_timeout` | period | `300` s | Outbound polling idle timeout |
| `s2s_bosh_cache_ttl` | integer | `3600` s | Positive endpoint cache TTL |
| `s2s_bosh_cache_negative_ttl` | integer | `600` s | Negative endpoint cache TTL (domain has no BOSH S2S) |

---

## 9. Dependencies

### 9.1 Prosody core modules

| Module | Role |
|---|---|
| `prosody.core.s2smanager` | `new_incoming`, `destroy_session` |
| `prosody.util.xmppstream` | BOSH body parser (re-entrant stream) |
| `prosody.util.stanza` | Stanza construction and serialisation |
| `prosody.util.uuid` | UUID generation for `sid` and `authid` |
| `prosody.util.async` | `runner` for per-session coroutine dispatch |
| `prosody.util.encodings` | `stringprep.nameprep` for domain validation |
| `prosody.util.cache` | LRU cache for `bosh_responses` replay buffer |
| `prosody.util.xml` | `parse` (LuaExpat wrapper) for outbound response parsing |
| `prosody.util.random` | `bytes(4)` for cryptographic RID seed |
| `prosody.net.http` | Outbound HTTPS requests (host-meta, BOSH polls) |
| `prosody.util.json` | Decode `host-meta.json` |

### 9.2 External

| Library | Version | Role |
|---|---|---|
| LuaExpat | ≥ 1.3 | XML parsing via `prosody.util.xml` |
| LuaSec | ≥ 1.0 | TLS for outbound `net.http` requests |

### 9.3 Prosody plugin dependencies (declared at runtime)

```lua
module:depends("s2s");   -- mod_s2s must be loaded for the host
module:depends("http");  -- mod_http provides the HTTP server
```

---

## 10. Deployment

### 10.1 Endpoint

The module registers `POST /s2s-bosh` via `module:provides("http", ...)`. With a default Prosody HTTP prefix of `https://{domain}`, the full URL is `https://dure.co/s2s-bosh`.

Advertise this URL in `/.well-known/host-meta.json` so peers can discover it:

```json
{
  "links": [
    {
      "rel": "urn:xmpp:alt-connections:s2s-xbosh",
      "href": "https://dure.co/s2s-bosh"
    }
  ]
}
```

### 10.2 Docker Compose (dure-mycart stack)

Three-container architecture:

```
dure-mycart (HTTP 80/tcp)
  └─ xmpp-proxy (QUIC 443/udp, Direct TLS 5222/5223/5269/tcp)
       └─ prosody (172.19.0.2, internal)
```

Custom modules are bind-mounted read-only from the host:

```yaml
volumes:
  - ./custom-modules:/usr/lib/prosody/custom:ro
```

The module is loaded via `plugin_paths = { "/usr/lib/prosody/custom" }` in `prosody.cfg.lua`.

### 10.3 Reverse proxy

The BOSH S2S endpoint is exposed through the same HTTPS terminator as the C2S BOSH and WebSocket endpoints. The `request.secure` flag is set by Prosody's HTTP layer when the connection arrives on a TLS port or with a trusted `X-Forwarded-Proto: https` header. Set `consider_bosh_s2s_secure = true` only if the proxy is on the same host and plain-HTTP connections from the network are impossible.

---

## 11. Caveats

1. **Not auto-discovered.** No existing XMPP server implementation queries `host-meta.json` for `urn:xmpp:alt-connections:s2s-xbosh`. Both endpoints must be manually configured or the discovery must be driven by a custom `s2sout-pre-connect-bosh` hook on each peer.

2. **Fallback only.** This module is triggered by `s2sout-pre-connect-bosh` at priority 90, below the WebSocket hook (100). It is never tried unless WebSocket S2S has already failed or is absent.

3. **No `<stream:stream>` on the wire.** BOSH abstracts the XMPP stream. The outbound code synthesises a `<stream:stream>` opener from the BOSH session-open response so the unmodified `mod_s2s` state machine can operate, but this XML never traverses the network.

4. **`consider_bosh_s2s_secure` overrides TLS.** Setting this to `true` marks every BOSH S2S session as secure, suppressing STARTTLS offers and dialback downgrade-attack detection. Use only when TLS termination is guaranteed at the network boundary.

5. **Domain counter leak.** Sessions destroyed by the inactivity timer do not decrement `sessions_by_domain`. High churn of idle sessions can suppress new connections until the module reloads or `bosh_close_stream` runs.

6. **Response replay cache is small.** `bosh_responses` holds only 2 entries (`BOSH_HOLD + 1`). If a network retransmit arrives for a request more than 2 POSTs ago, no cached response exists and the session terminates with `item-not-found`.

7. **Outbound endpoint cache is in-memory.** `bosh_endpoint_cache` is a plain Lua table scoped to the module. It does not survive a module reload and is not shared across worker processes.

---

## 12. Test Scripts

Located in `prosody-mycart-stack/tools/xmpp-s2s-tester/`:

| Script | Purpose |
|---|---|
| `test-bosh-s2s.mjs` | Inbound S2S BOSH regression: session init, dialback acceptance, bidi acceptance. 7 assertions. |
| `test-bosh-s2s-security.mjs` | Security hardening TDD suite: authid≠sid, session cap, 32-bit RID, RID overflow, bidi deferral, secure attr. 11 assertions. |
| `run-c2s-bosh-s2s-test.mjs` | Integration: C2S BOSH session (`/http-bind`) → authenticate → bind → message → triggers S2S. 7 assertions. |
| `run-c2s-s2s-test.mjs` | Integration: C2S WebSocket → message → triggers outbound S2S (non-BOSH C2S path). |

**Run against a live server via SSH tunnel:**

```bash
ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60

# S2S BOSH tests (inbound)
node test-bosh-s2s.mjs --bosh-url http://localhost:15280/s2s-bosh \
  --from-domain getonthe.top --to-domain dure.co

# Security suite
node test-bosh-s2s-security.mjs --bosh-url http://localhost:15280/s2s-bosh \
  --from-domain getonthe.top --to-domain dure.co

# C2S BOSH integration
node run-c2s-bosh-s2s-test.mjs --bosh-url http://localhost:15280/http-bind
```

---

## 13. References

| Ref | XEP | Title | Role in module |
|---|---|---|---|
| [XEP-0124] | 0124 | Bidirectional-streams Over Synchronous HTTP (BOSH) | Core transport: `<body>` framing, `sid`, `rid`, `hold`, `wait`, response cache |
| [XEP-0206] | 0206 | XMPP Over BOSH | XMPP stream semantics over BOSH; `xmlns:xmpp='urn:xmpp:xbosh'` attributes |
| [XEP-0220] | 0220 | Server Dialback | Authentication mechanism; `authid` as stream ID in HMAC key computation |
| [XEP-0288] | 0288 | Bidirectional Server-to-Server Connections | `<bidi/>` stream feature; deferred until post-auth |
| [XEP-0156] | 0156 | Discovering Alternative XMPP Connection Methods | `host-meta.json` discovery; `urn:xmpp:alt-connections:s2s-xbosh` relation (custom, not in XEP) |
| [XEP-0375] | 0375 | XML Patterns | DNSSEC/DANE recommendation; not implemented |
| [XEP-0467] | 0467 | XMPP over QUIC | Transport layer used by `xmpp-proxy` in this stack; not directly used by this module |
| [RFC 6120] | — | XMPP Core | `<stream:stream>` semantics, stream error conditions |
| [RFC 7590] | — | Use of TLS in XMPP | Guidance underpinning `consider_bosh_s2s_secure` caveat |
