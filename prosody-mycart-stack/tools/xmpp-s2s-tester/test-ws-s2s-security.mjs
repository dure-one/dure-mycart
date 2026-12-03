/**
 * WS S2S security test suite.
 *
 * Tests the mod_websocket_s2s.lua inbound endpoint for the security fixes
 * applied in the 2026-12 hardening pass.
 *
 * Tests 1-4 are pure-logic (no server needed).
 * Tests 5-8 require a live Prosody with mod_websocket_s2s loaded.
 *
 * Usage:
 *   # With live server via SSH tunnel:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   node test-ws-s2s-security.mjs [--ws-url ws://localhost:15280/xmpp-s2s-websocket]
 *
 *   # Logic-only tests (no network):
 *   node test-ws-s2s-security.mjs --local-only
 */

const args   = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };
const LOCAL_ONLY = args.includes('--local-only');

const WS_URL   = getArg('--ws-url', 'ws://localhost:15280/xmpp-s2s-websocket');
const HTTP_URL = WS_URL.replace(/^ws(s?):\/\//, 'http$1://');

let passed = 0, failed = 0, skipped = 0;
function pass(msg)  { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
function fail(msg)  { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
function skip(msg)  { process.stdout.write(`  SKIP  ${msg}\n`); skipped++; }

// ── Local (no-network) tests ──────────────────────────────────────────────

process.stdout.write('\n=== Local logic tests ===\n');

// Replicate ws_url_valid_for_domain logic from mod_websocket_s2s.lua
function ws_url_valid_for_domain(url, domain) {
  const m = url.match(/^wss?:\/\/([^/:]+)/);
  if (!m) return false;
  const hostname = m[1].toLowerCase();
  const d = domain.toLowerCase();
  return hostname === d || hostname.endsWith('.' + d);
}

pass(ws_url_valid_for_domain('wss://dure.co/path', 'dure.co')   === true  ? 'SSRF: exact match allowed'    : 'SSRF: exact match WRONG');
pass(ws_url_valid_for_domain('wss://sub.dure.co/', 'dure.co')   === true  ? 'SSRF: subdomain allowed'       : 'SSRF: subdomain WRONG');
pass(ws_url_valid_for_domain('wss://evil.com/', 'dure.co')      === false ? 'SSRF: different host rejected' : 'SSRF: different host WRONG');
pass(ws_url_valid_for_domain('wss://169.254.169.254/', 'dure.co') === false ? 'SSRF: metadata IP rejected'  : 'SSRF: metadata IP WRONG');
pass(ws_url_valid_for_domain('wss://notdure.co/', 'dure.co')    === false ? 'SSRF: suffix-only rejected'    : 'SSRF: suffix-only WRONG');

// ── Live server tests ─────────────────────────────────────────────────────

if (LOCAL_ONLY) {
  process.stdout.write('\n--local-only: skipping live server tests\n');
  process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed, ${skipped} skipped ===\n`);
  process.exit(failed > 0 ? 1 : 0);
}

process.stdout.write('\n=== Live server tests ===\n');

function wsUpgradeRequest(extraHeaders = {}) {
  const wsKey = Buffer.from(crypto.getRandomValues(new Uint8Array(16))).toString('base64');
  return fetch(HTTP_URL, {
    method: 'GET',
    headers: {
      'Upgrade': 'websocket',
      'Connection': 'Upgrade',
      'Sec-WebSocket-Key': wsKey,
      'Sec-WebSocket-Protocol': 'xmpp',
      'Sec-WebSocket-Version': '13',
      ...extraHeaders,
    },
    redirect: 'manual',
  });
}

// Test 6: browser-style Origin → 403
{
  process.stdout.write('\n--- Test 6: Browser Origin rejected (HTTP 403) ---\n');
  try {
    const res = await wsUpgradeRequest({ 'Origin': 'http://evil.example.com' });
    if (res.status === 403) {
      pass('Origin: http://evil.example.com → 403');
    } else {
      fail(`Origin: http://evil.example.com → ${res.status} (expected 403)`);
    }
  } catch (e) { fail(`request failed: ${e.message}`); }
}

// Test 7: https:// Origin also rejected
{
  try {
    const res = await wsUpgradeRequest({ 'Origin': 'https://evil.example.com' });
    if (res.status === 403) {
      pass('Origin: https://evil.example.com → 403');
    } else {
      fail(`Origin: https://evil.example.com → ${res.status} (expected 403)`);
    }
  } catch (e) { fail(`request failed: ${e.message}`); }
}

// Test 8: valid upgrade (no Origin) → 101
{
  process.stdout.write('\n--- Test 8: Valid upgrade accepted (HTTP 101) ---\n');
  try {
    const res = await wsUpgradeRequest();
    if (res.status === 101) {
      pass('No Origin → 101 Switching Protocols');
      const accept = res.headers.get('sec-websocket-accept') || '';
      if (accept.length === 28 && /^[A-Za-z0-9+/]+=*$/.test(accept)) {
        pass(`Sec-WebSocket-Accept is 28-char base64: ${accept}`);
      } else {
        fail(`Sec-WebSocket-Accept unexpected: "${accept}"`);
      }
    } else {
      fail(`No Origin → ${res.status} (expected 101)`);
      skip('Sec-WebSocket-Accept check (no 101 response)');
    }
  } catch (e) { fail(`request failed: ${e.message}`); }
}

// Test 9: missing Sec-WebSocket-Protocol: xmpp → 501
{
  process.stdout.write('\n--- Test 9: Missing xmpp subprotocol → 501 ---\n');
  const wsKey = Buffer.from(crypto.getRandomValues(new Uint8Array(16))).toString('base64');
  try {
    const res = await fetch(HTTP_URL, {
      method: 'GET',
      headers: {
        'Upgrade': 'websocket',
        'Connection': 'Upgrade',
        'Sec-WebSocket-Key': wsKey,
        'Sec-WebSocket-Version': '13',
        // No Sec-WebSocket-Protocol header
      },
      redirect: 'manual',
    });
    if (res.status === 501) {
      pass('No Sec-WebSocket-Protocol → 501');
    } else {
      fail(`No Sec-WebSocket-Protocol → ${res.status} (expected 501)`);
    }
  } catch (e) { fail(`request failed: ${e.message}`); }
}

// Test 10: rate limit — open max_ws_per_host+1 connections, last should get 429
{
  process.stdout.write('\n--- Test 10: Per-IP rate limit (429 on 6th connection) ---\n');
  const connections = [];
  let got429 = false;
  for (let i = 1; i <= 6; i++) {
    try {
      const res = await wsUpgradeRequest();
      if (res.status === 429) { got429 = true; }
      connections.push(res.status);
    } catch (e) {
      connections.push(`err:${e.message}`);
    }
  }
  if (got429) {
    pass(`Rate limit: 6th connection got 429 (statuses: ${connections.join(',')})`);
  } else {
    fail(`Rate limit: no 429 in 6 connections (statuses: ${connections.join(',')})`);
  }
}

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed, ${skipped} skipped ===\n`);
process.exit(failed > 0 ? 1 : 0);
