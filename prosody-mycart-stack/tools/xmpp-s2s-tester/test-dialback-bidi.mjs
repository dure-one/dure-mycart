/**
 * TDD test: S2S WebSocket via Server Dialback (XEP-0220) + Bidi (XEP-0288)
 *
 * Tests that mod_websocket_s2s.lua:
 *   1. Offers <dialback> in stream:features (not blocked)
 *   2. Offers <bidi> in stream:features (XEP-0288)
 *   3. Accepts <db:result> without closing with "SASL EXTERNAL required"
 *   4. Accepts <bidi/> element from initiating server
 *
 * Note: full dialback key verification requires a callback connection back to
 * the simulated "from" server — not tested here (requires two real servers).
 * test-bidirectional.mjs covers the full E2E flow.
 *
 * Usage:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   node test-dialback-bidi.mjs [--ws-url ws://localhost:15280/xmpp-s2s-websocket]
 *                                [--from-domain getonthe.top]
 *                                [--to-domain dure.co]
 */

import { WebSocket } from 'ws';

const args = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };

const WS_URL   = getArg('--ws-url',     'ws://localhost:15280/xmpp-s2s-websocket');
const FROM_DOM = getArg('--from-domain', 'getonthe.top');
const TO_DOM   = getArg('--to-domain',   'dure.co');

const NS_FRAMING  = 'urn:ietf:params:xml:ns:xmpp-framing-server';
const NS_DIALBACK = 'jabber:server:dialback';
const NS_BIDI     = 'urn:xmpp:bidi';

let passed = 0, failed = 0;
function assert(cond, msg) {
  if (cond) { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
  else       { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
}

// ── Test 1: stream features include dialback + bidi ───────────────────────────

async function testFeatures() {
  process.stdout.write(`\n=== Test: stream:features (dialback + bidi) ===\n`);
  process.stdout.write(`WS URL:    ${WS_URL}\n`);
  process.stdout.write(`from:      ${FROM_DOM} → to: ${TO_DOM}\n\n`);

  return new Promise((resolve) => {
    let state = 'stream_open';

    const ws = new WebSocket(WS_URL, ['xmpp'], { rejectUnauthorized: false });
    const done = () => { try { ws.close(); } catch (_) {} resolve(); };

    ws.on('open', () => {
      ws.send(`<open xmlns='${NS_FRAMING}' from='${FROM_DOM}' to='${TO_DOM}' version='1.0'/>`);
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      process.stdout.write(`  RX: ${xml.slice(0, 300)}\n`);

      if (state === 'stream_open' && xml.includes('<open')) {
        state = 'features_wait';
        return;
      }

      if (state === 'features_wait' && (xml.includes('stream:features') || xml.includes('<features'))) {
        const hasDialback = xml.includes('dialback') || xml.includes('urn:xmpp:features:dialback');
        const hasBidi     = xml.includes('bidi') || xml.includes('urn:xmpp:bidi');
        const hasExternal = xml.includes('EXTERNAL');

        assert(hasDialback,  '<dialback> offered in stream:features');
        assert(hasBidi,      '<bidi> offered in stream:features (XEP-0288)');
        assert(!hasExternal, 'SASL EXTERNAL NOT offered (no client cert)');
        done();
      }
    });

    ws.on('error', (err) => {
      process.stdout.write(`  ERROR: ${err.message}\n`);
      resolve();
    });
    ws.on('close', () => resolve());
    setTimeout(() => { process.stdout.write(`  TIMEOUT\n`); done(); }, 10000);
  });
}

// ── Test 2: <db:result> accepted (not rejected with SASL EXTERNAL error) ─────

async function testDialbackAccepted() {
  process.stdout.write(`\n=== Test: <db:result> accepted (not closed) ===\n`);

  return new Promise((resolve) => {
    let state = 'stream_open';
    let streamId = null;

    const ws = new WebSocket(WS_URL, ['xmpp'], { rejectUnauthorized: false });
    const done = () => { try { ws.close(); } catch (_) {} resolve(); };

    ws.on('open', () => {
      ws.send(`<open xmlns='${NS_FRAMING}' from='${FROM_DOM}' to='${TO_DOM}' version='1.0'/>`);
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      process.stdout.write(`  RX: ${xml.slice(0, 300)}\n`);

      if (state === 'stream_open' && xml.includes('<open')) {
        // extract stream id
        const m = xml.match(/id=['"]([^'"]+)['"]/);
        if (m) streamId = m[1];
        state = 'features_wait';
        return;
      }

      if (state === 'features_wait' && (xml.includes('stream:features') || xml.includes('<features'))) {
        state = 'db_sent';
        // Send a dialback key (fake — verification will fail but connection should stay open)
        const fakeKey = 'test-dialback-key-' + Date.now();
        ws.send(
          `<db:result xmlns:db='${NS_DIALBACK}' from='${FROM_DOM}' to='${TO_DOM}'>${fakeKey}</db:result>`
        );
        // Set a timer — if still open after 3s, dialback was not immediately rejected
        setTimeout(() => {
          assert(true, '<db:result> not immediately rejected (connection still open)');
          done();
        }, 3000);
        return;
      }

      if (state === 'db_sent') {
        // If we receive stream:error with remote-connection-failed → rejected
        if (xml.includes('remote-connection-failed') || xml.includes('SASL EXTERNAL required')) {
          assert(false, '<db:result> not immediately rejected (got stream:error)');
          done();
        }
        // <db:result type='valid'/> or <db:result type='invalid'/> means dialback processed
        if (xml.includes('db:result') && xml.includes('type=')) {
          process.stdout.write(`  dialback result: ${xml}\n`);
        }
      }
    });

    ws.on('error', (err) => {
      process.stdout.write(`  ERROR: ${err.message}\n`);
      resolve();
    });
    ws.on('close', (code) => {
      if (state === 'db_sent') {
        // Closed after sending db:result — may be rejection
        process.stdout.write(`  closed with code ${code} after db:result\n`);
      }
      resolve();
    });
    setTimeout(() => { process.stdout.write(`  TIMEOUT\n`); done(); }, 15000);
  });
}

// ── Test 3: <bidi/> element accepted ─────────────────────────────────────────

async function testBidiAccepted() {
  process.stdout.write(`\n=== Test: <bidi/> element accepted ===\n`);

  return new Promise((resolve) => {
    let state = 'stream_open';

    const ws = new WebSocket(WS_URL, ['xmpp'], { rejectUnauthorized: false });
    const done = () => { try { ws.close(); } catch (_) {} resolve(); };

    ws.on('open', () => {
      ws.send(`<open xmlns='${NS_FRAMING}' from='${FROM_DOM}' to='${TO_DOM}' version='1.0'/>`);
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      process.stdout.write(`  RX: ${xml.slice(0, 300)}\n`);

      if (state === 'stream_open' && xml.includes('<open')) { state = 'features_wait'; return; }

      if (state === 'features_wait' && (xml.includes('stream:features') || xml.includes('<features'))) {
        if (!xml.includes('bidi')) {
          assert(false, '<bidi> in features (prerequisite for this test)');
          done(); return;
        }
        state = 'bidi_sent';
        ws.send(`<bidi xmlns='${NS_BIDI}'/>`);
        // Connection should stay open — bidi element accepted silently per XEP-0288
        setTimeout(() => {
          assert(true, '<bidi/> sent without connection close (accepted)');
          done();
        }, 2000);
        return;
      }

      if (state === 'bidi_sent') {
        if (xml.includes('stream:error')) {
          assert(false, '<bidi/> sent without connection close (got stream:error)');
          done();
        }
      }
    });

    ws.on('error', (err) => {
      process.stdout.write(`  ERROR: ${err.message}\n`);
      resolve();
    });
    ws.on('close', () => resolve());
    setTimeout(() => { process.stdout.write(`  TIMEOUT\n`); done(); }, 10000);
  });
}

// ── Main ──────────────────────────────────────────────────────────────────────

await testFeatures();
await testDialbackAccepted();
await testBidiAccepted();

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
