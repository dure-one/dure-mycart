/**
 * Bidirectional S2S test: dure.co ↔ getonthe.top
 *
 * Uses direct SSH tunnels (bypassing Cloudflare) to test that both servers
 * correctly handle SASL EXTERNAL via CF mTLS Client-Cert header injection.
 *
 * Direction A: simulated getonthe.top → dure.co   (port 15280)
 * Direction B: simulated dure.co → getonthe.top   (port 15281)
 *
 * Run with:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   ssh -f -L 15281:172.19.0.2:5280 root@35.208.182.80 sleep 60
 *   node test-bidirectional.mjs
 */

import { WebSocket } from 'ws';
import { execSync } from 'child_process';
import { mkdtempSync, readFileSync, rmSync } from 'fs';
import { tmpdir } from 'os';
import { join } from 'path';

const NS_FRAMING = 'urn:ietf:params:xml:ns:xmpp-framing-server';
const NS_SASL    = 'urn:ietf:params:xml:ns:xmpp-sasl';

let passed = 0, failed = 0;
function assert(cond, msg) {
  if (cond) { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
  else       { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
}

function generateCert(domain) {
  const dir = mkdtempSync(join(tmpdir(), 'bidir-test-'));
  execSync(
    `openssl req -x509 -newkey rsa:2048 -keyout "${dir}/key.pem" -out "${dir}/cert.pem" ` +
    `-days 1 -subj "/CN=${domain}" -addext "subjectAltName=DNS:${domain}" -nodes -quiet 2>/dev/null`,
    { stdio: ['pipe','pipe','pipe'] }
  );
  execSync(`openssl x509 -in "${dir}/cert.pem" -outform DER -out "${dir}/cert.der"`);
  const der = readFileSync(`${dir}/cert.der`);
  rmSync(dir, { recursive: true });
  return `:${der.toString('base64')}:`;
}

async function testDirection(label, wsUrl, fromDomain, toDomain) {
  process.stdout.write(`\n=== ${label}: ${fromDomain} → ${toDomain} ===\n`);
  const clientCertHeader = generateCert(fromDomain);

  return new Promise((resolve) => {
    let state = 'stream_open';

    const ws = new WebSocket(wsUrl, ['xmpp'], {
      headers: { 'Client-Cert': clientCertHeader },
      rejectUnauthorized: false,
    });

    const done = (ok) => { try { ws.close(); } catch (_) {} resolve(ok); };

    ws.on('open', () => {
      ws.send(`<open xmlns='${NS_FRAMING}' from='${fromDomain}' to='${toDomain}' version='1.0'/>`);
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      process.stdout.write(`  RX: ${xml.slice(0, 200)}\n`);

      if (state === 'stream_open' && xml.includes('<open')) { state = 'features_wait'; return; }

      if (state === 'features_wait' && (xml.includes('stream:features') || xml.includes('<features'))) {
        const extOffered = xml.includes('EXTERNAL');
        assert(extOffered, `SASL EXTERNAL offered by ${toDomain}`);
        if (!extOffered) { done(false); return; }
        state = 'auth_sent';
        ws.send(`<auth xmlns='${NS_SASL}' mechanism='EXTERNAL'>=</auth>`);
        return;
      }

      if (state === 'auth_sent') {
        const ok = xml.includes('<success');
        assert(ok, `SASL EXTERNAL <success/> from ${toDomain}`);
        done(ok);
      }
    });

    ws.on('error', (err) => {
      process.stdout.write(`  ERROR: ${err.message}\n`);
      if (err.code === 'ECONNREFUSED') process.stdout.write(`  → tunnel not running?\n`);
      done(false);
    });

    ws.on('close', () => resolve(false));
    setTimeout(() => { process.stdout.write(`  TIMEOUT\n`); done(false); }, 15000);
  });
}

// getonthe.top → dure.co  (tunnel: 15280 → dure.co prosody:5280)
await testDirection(
  'Direction A',
  'ws://localhost:15280/xmpp-s2s-websocket',
  'getonthe.top',
  'dure.co'
);

// dure.co → getonthe.top  (tunnel: 15281 → getonthe.top prosody:5280)
await testDirection(
  'Direction B',
  'ws://localhost:15281/xmpp-s2s-websocket',
  'dure.co',
  'getonthe.top'
);

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
