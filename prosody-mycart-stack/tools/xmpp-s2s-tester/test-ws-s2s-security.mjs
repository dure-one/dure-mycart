/**
 * WS S2S security test suite.
 *
 * Tests 1-5 are pure logic (no server needed).
 * Tests 6-10 require a live Prosody with mod_websocket_s2s loaded.
 *
 * Usage:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   node test-ws-s2s-security.mjs [--ws-url ws://localhost:15280/xmpp-s2s-websocket]
 *   node test-ws-s2s-security.mjs --local-only
 */

import http from 'http';

const args   = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };
const LOCAL_ONLY = args.includes('--local-only');

const WS_URL = getArg('--ws-url', 'ws://localhost:15280/xmpp-s2s-websocket');
const url    = new URL(WS_URL.replace(/^ws/, 'http'));

let passed = 0, failed = 0, skipped = 0;
function pass(msg)  { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
function fail(msg)  { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
function skip(msg)  { process.stdout.write(`  SKIP  ${msg}\n`); skipped++; }

// ── Local (no-network) tests ──────────────────────────────────────────────

process.stdout.write('\n=== Local logic tests ===\n');

function ws_url_valid_for_domain(u, domain) {
  const m = u.match(/^wss?:\/\/([^/:]+)/);
  if (!m) return false;
  const hostname = m[1].toLowerCase();
  const d = domain.toLowerCase();
  return hostname === d || hostname.endsWith('.' + d);
}

(ws_url_valid_for_domain('wss://dure.co/path', 'dure.co')     === true)  ? pass('SSRF: exact match allowed')    : fail('SSRF: exact match WRONG');
(ws_url_valid_for_domain('wss://sub.dure.co/', 'dure.co')     === true)  ? pass('SSRF: subdomain allowed')       : fail('SSRF: subdomain WRONG');
(ws_url_valid_for_domain('wss://evil.com/', 'dure.co')        === false) ? pass('SSRF: different host rejected') : fail('SSRF: different host WRONG');
(ws_url_valid_for_domain('wss://169.254.169.254/', 'dure.co') === false) ? pass('SSRF: metadata IP rejected')    : fail('SSRF: metadata IP WRONG');
(ws_url_valid_for_domain('wss://notdure.co/', 'dure.co')      === false) ? pass('SSRF: suffix-only rejected')    : fail('SSRF: suffix-only WRONG');

// ── Live server tests ─────────────────────────────────────────────────────

if (LOCAL_ONLY) {
  process.stdout.write('\n--local-only: skipping live server tests\n');
  process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed, ${skipped} skipped ===\n`);
  process.exit(failed > 0 ? 1 : 0);
}

process.stdout.write('\n=== Live server tests ===\n');

// Use http.request to handle both 101 and non-101 responses.
// keepSocket=true: return the socket in the result without destroying it
// (caller must destroy it). Used by Test 10 to hold all connections open
// until all 6 are established before any socket.destroy() fires.
function wsRequest(extraHeaders = {}, keepSocket = false) {
  return new Promise((resolve, reject) => {
    const wsKey = Buffer.from(
      Array.from({ length: 16 }, () => Math.floor(Math.random() * 256))
    ).toString('base64');

    const opts = {
      hostname: url.hostname,
      port: parseInt(url.port) || 80,
      path: url.pathname,
      method: 'GET',
      headers: {
        'Upgrade': 'websocket',
        'Connection': 'Upgrade',
        'Sec-WebSocket-Key': wsKey,
        'Sec-WebSocket-Protocol': 'xmpp',
        'Sec-WebSocket-Version': '13',
        ...extraHeaders,
      },
    };

    const req = http.request(opts, (res) => {
      // Non-101: read body and return
      let body = '';
      res.on('data', d => body += d);
      res.on('end', () => resolve({
        status: res.statusCode,
        headers: res.headers,
        wsKey,
        body,
        socket: null,
      }));
    });

    req.on('upgrade', (res, socket) => {
      // 101 Switching Protocols
      if (!keepSocket) socket.destroy();
      resolve({ status: 101, headers: res.headers, wsKey, socket: keepSocket ? socket : null });
    });

    req.setTimeout(8000, () => {
      req.destroy();
      reject(new Error('timeout'));
    });
    req.on('error', reject);
    req.end();
  });
}

// Test 6: browser-style http:// Origin → 403
{
  process.stdout.write('\n--- Test 6: Browser Origin (http://) rejected → 403 ---\n');
  try {
    const r = await wsRequest({ 'Origin': 'http://evil.example.com' });
    r.status === 403
      ? pass(`Origin: http://evil.example.com → 403`)
      : fail(`Origin: http://evil.example.com → ${r.status} (expected 403)`);
  } catch (e) { fail(`request error: ${e.message}`); }
}

// Test 7: browser-style https:// Origin → 403
{
  try {
    const r = await wsRequest({ 'Origin': 'https://evil.example.com' });
    r.status === 403
      ? pass(`Origin: https://evil.example.com → 403`)
      : fail(`Origin: https://evil.example.com → ${r.status} (expected 403)`);
  } catch (e) { fail(`request error: ${e.message}`); }
}

// Test 8: valid upgrade (no Origin) → 101 + valid Sec-WebSocket-Accept
{
  process.stdout.write('\n--- Test 8: Valid upgrade (no Origin) → 101 ---\n');
  try {
    const r = await wsRequest();
    if (r.status === 101) {
      pass('No Origin → 101 Switching Protocols');
      const accept = r.headers['sec-websocket-accept'] || '';
      (accept.length === 28 && /^[A-Za-z0-9+/]+=*$/.test(accept))
        ? pass(`Sec-WebSocket-Accept valid base64 (${accept})`)
        : fail(`Sec-WebSocket-Accept unexpected: "${accept}"`);
    } else {
      fail(`No Origin → ${r.status} (expected 101)`);
      skip('Sec-WebSocket-Accept check (no 101)');
    }
  } catch (e) { fail(`request error: ${e.message}`); }
}

// Test 9: missing Sec-WebSocket-Protocol: xmpp → 501
{
  process.stdout.write('\n--- Test 9: Missing xmpp subprotocol → 501 ---\n');
  try {
    const wsKey = Buffer.from(
      Array.from({ length: 16 }, () => Math.floor(Math.random() * 256))
    ).toString('base64');

    const r = await new Promise((resolve, reject) => {
      const req = http.request({
        hostname: url.hostname,
        port: parseInt(url.port) || 80,
        path: url.pathname,
        method: 'GET',
        headers: {
          'Upgrade': 'websocket',
          'Connection': 'Upgrade',
          'Sec-WebSocket-Key': wsKey,
          'Sec-WebSocket-Version': '13',
          // No Sec-WebSocket-Protocol
        },
      }, (res) => {
        let body = '';
        res.on('data', d => body += d);
        res.on('end', () => resolve({ status: res.statusCode }));
      });
      req.on('upgrade', (res, socket) => { socket.destroy(); resolve({ status: 101 }); });
      req.setTimeout(8000, () => { req.destroy(); reject(new Error('timeout')); });
      req.on('error', reject);
      req.end();
    });

    r.status === 501
      ? pass(`No Sec-WebSocket-Protocol → 501`)
      : fail(`No Sec-WebSocket-Protocol → ${r.status} (expected 501)`);
  } catch (e) { fail(`request error: ${e.message}`); }
}

// Test 11: stream open exchange — after 101, send XEP-0468 <open> and expect server
// to respond with its own <open>. Catches session_open_stream being nil (the outbound
// forward-declaration bug) manifesting on the inbound side: a nil open_stream would
// cause an error when streamopened fires, so the server would close instead of replying.
{
  process.stdout.write('\n--- Test 11: Stream open exchange (send <open>, receive <open>) ---\n');
  try {
    const r = await wsRequest({}, true);
    if (r.status !== 101) {
      fail(`Stream exchange: upgrade failed (${r.status}), skipping`);
      skip('Stream exchange: no socket');
    } else {
      const sock = r.socket;
      const openStanza =
        "<open xmlns='urn:ietf:params:xml:ns:xmpp-framing' " +
        "to='localhost' from='test.example.com' version='1.0'/>";
      // Build a masked WebSocket text frame (RFC 6455 §5.1: clients MUST mask)
      const payload = Buffer.from(openStanza, 'utf8');
      const mask    = Buffer.from([0x9f, 0x3c, 0x1a, 0x77]);
      const masked  = Buffer.allocUnsafe(payload.length);
      for (let i = 0; i < payload.length; i++) masked[i] = payload[i] ^ mask[i % 4];
      const hdr = payload.length < 126
        ? Buffer.from([0x81, 0x80 | payload.length, ...mask])
        : Buffer.from([0x81, 0xFE, payload.length >> 8, payload.length & 0xFF, ...mask]);
      sock.write(Buffer.concat([hdr, masked]));

      // Read up to 4s for server's <open> frame
      const reply = await new Promise(res => {
        let buf = Buffer.alloc(0);
        const tid = setTimeout(() => { sock.destroy(); res(null); }, 4000);
        sock.on('data', chunk => {
          buf = Buffer.concat([buf, chunk]);
          // Try to decode first text frame
          if (buf.length < 2) return;
          const len = buf[1] & 0x7F;
          const off = len < 126 ? 2 : (len === 126 ? 4 : 10);
          if (buf.length >= off + len) {
            clearTimeout(tid);
            sock.destroy();
            res(buf.slice(off, off + len).toString('utf8'));
          }
        });
        sock.on('error', () => { clearTimeout(tid); res(null); });
        sock.on('close', () => { clearTimeout(tid); res(null); });
      });

      if (reply && reply.includes('<open') && reply.includes('xmpp-framing')) {
        pass(`Stream exchange: received <open> from server`);
      } else if (reply) {
        fail(`Stream exchange: unexpected response: ${reply.slice(0, 120)}`);
      } else {
        fail('Stream exchange: timeout — server did not respond to <open>');
      }
    }
  } catch (e) { fail(`Stream exchange: request error: ${e.message}`); }
}

// Test 10: per-IP rate limit — open max+1 connections with keepSocket=true so no
// socket.destroy() fires until all 6 have resolved. This ensures the counter reaches
// max before any RST-triggered decrements arrive.
{
  process.stdout.write('\n--- Test 10: Per-IP rate limit (concurrent connections → 429) ---\n');
  const results = await Promise.all(
    Array.from({ length: 6 }, () =>
      wsRequest({}, true).catch(e => ({ status: 0, err: e.message, socket: null }))
    )
  );
  // Destroy all held sockets now
  for (const r of results) { if (r.socket) r.socket.destroy(); }
  const statuses = results.map(r => r.status);
  const got429 = statuses.includes(429);
  got429
    ? pass(`Rate limit: 429 received (statuses: ${statuses.join(',')})`)
    : fail(`Rate limit: no 429 in ${statuses.length} concurrent connections (statuses: ${statuses.join(',')})`);
}

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed, ${skipped} skipped ===\n`);

// Let Prosody process all socket.destroy() RSTs so ws_sessions_by_ip drains
// to 0 before this process exits. Without this, a rapid re-run sees leftover
// counts and Test 8 (valid upgrade) gets 429 instead of 101.
await new Promise(r => setTimeout(r, 3000));
process.exit(failed > 0 ? 1 : 0);
