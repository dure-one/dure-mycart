/**
 * TDD test: inbound S2S via Cloudflare mTLS Client-Cert header (mod_s2s_cf_mtls)
 *
 * Tests that mod_s2s_cf_mtls.lua correctly reads the RFC 9440 Client-Cert header,
 * verifies the cert identity against session.from_host, and causes mod_saslauth to
 * offer + accept SASL EXTERNAL for the inbound WebSocket S2S session.
 *
 * Requirements:
 *   - mod_s2s_cf_mtls deployed on Prosody
 *   - SSH tunnel: ssh -L 5280:172.19.0.2:5280 -i KEY root@35.212.193.170 -N
 *   - openssl in PATH (for cert generation)
 *
 * Usage:
 *   node test-cf-mtls-inbound.mjs [--ws-url ws://localhost:5280/xmpp-s2s-websocket]
 *                                  [--from-domain test-s2s.example.com]
 *                                  [--to-domain dure.co]
 */

import { WebSocket } from 'ws';
import { execSync } from 'child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'fs';
import { tmpdir } from 'os';
import { join } from 'path';

const args = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };

const WS_URL     = getArg('--ws-url',     'ws://localhost:5280/xmpp-s2s-websocket');
const FROM_DOM   = getArg('--from-domain', 'test-s2s.example.com');
const TO_DOM     = getArg('--to-domain',   'dure.co');

const NS_FRAMING = 'urn:ietf:params:xml:ns:xmpp-framing-server';
const NS_SASL    = 'urn:ietf:params:xml:ns:xmpp-sasl';

// ── Test state machine ───────────────────────────────────────────────────────

let passed = 0;
let failed = 0;

function assert(cond, msg) {
  if (cond) {
    process.stdout.write(`  PASS  ${msg}\n`);
    passed++;
  } else {
    process.stdout.write(`  FAIL  ${msg}\n`);
    failed++;
  }
}

// ── Generate self-signed cert for FROM_DOM ───────────────────────────────────

function generateCert(domain) {
  const dir = mkdtempSync(join(tmpdir(), 'cf-mtls-test-'));
  const keyFile  = join(dir, 'key.pem');
  const certFile = join(dir, 'cert.pem');
  const derFile  = join(dir, 'cert.der');

  try {
    // Self-signed cert with dNSName SAN matching the test domain.
    // Prosody's verify_identity checks dNSName for xmpp-server service.
    execSync(
      `openssl req -x509 -newkey rsa:2048 -keyout "${keyFile}" -out "${certFile}" ` +
      `-days 1 -subj "/CN=${domain}" ` +
      `-addext "subjectAltName=DNS:${domain}" -nodes -quiet 2>/dev/null`,
      { stdio: ['pipe', 'pipe', 'pipe'] }
    );
    execSync(`openssl x509 -in "${certFile}" -outform DER -out "${derFile}"`);
    const der = readFileSync(derFile);
    return { der, dir };
  } catch (err) {
    rmSync(dir, { recursive: true });
    throw new Error(`openssl failed: ${err.message}`);
  }
}

function buildClientCertHeader(derBuffer) {
  // RFC 9440 format: :base64encodedDER:
  return `:${derBuffer.toString('base64')}:`;
}

// ── Run test ─────────────────────────────────────────────────────────────────

async function runTest() {
  process.stdout.write(`\n=== CF mTLS Inbound S2S Test ===\n`);
  process.stdout.write(`WS URL:      ${WS_URL}\n`);
  process.stdout.write(`from_domain: ${FROM_DOM}\n`);
  process.stdout.write(`to_domain:   ${TO_DOM}\n\n`);

  // Generate test cert
  let certDir;
  let clientCertHeader;
  try {
    const { der, dir } = generateCert(FROM_DOM);
    certDir = dir;
    clientCertHeader = buildClientCertHeader(der);
    process.stdout.write(`  cert generated for ${FROM_DOM} (${der.length} bytes DER)\n`);
  } catch (err) {
    process.stdout.write(`  SKIP  cert generation failed: ${err.message}\n`);
    process.stdout.write(`        install openssl and retry\n`);
    process.exit(1);
  }

  await new Promise((resolve) => {
    let state = 'stream_open';
    let featuresSeen = false;
    let externalOffered = false;

    const ws = new WebSocket(WS_URL, ['xmpp'], {
      headers: { 'Client-Cert': clientCertHeader },
      rejectUnauthorized: false,
    });

    const done = (exitCode) => {
      try { ws.close(); } catch (_) {}
      if (certDir) try { rmSync(certDir, { recursive: true }); } catch (_) {}
      resolve(exitCode);
    };

    ws.on('open', () => {
      process.stdout.write(`  connected\n`);
      ws.send(
        `<open xmlns='${NS_FRAMING}' from='${FROM_DOM}' to='${TO_DOM}' version='1.0'/>`
      );
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      process.stdout.write(`  RX: ${xml.slice(0, 300)}\n`);

      if (state === 'stream_open') {
        if (xml.includes('<open')) {
          state = 'features_wait';
        }
        return;
      }

      if (state === 'features_wait') {
        if (xml.includes('stream:features') || xml.includes('<features')) {
          featuresSeen = true;
          externalOffered = xml.includes('EXTERNAL');

          assert(featuresSeen,    'stream:features received');
          assert(externalOffered, 'SASL EXTERNAL offered in stream features');

          if (!externalOffered) {
            process.stdout.write(`  features XML: ${xml}\n`);
            done(1);
            return;
          }

          state = 'auth_sent';
          // RFC 4422: EXTERNAL initial response required; '=' means empty (use cert identity)
          ws.send(`<auth xmlns='${NS_SASL}' mechanism='EXTERNAL'>=</auth>`);
        }
        return;
      }

      if (state === 'auth_sent') {
        const success = xml.includes('<success');
        const failure = xml.includes('<failure');

        assert(success, 'SASL EXTERNAL <success/> received');
        if (failure) {
          process.stdout.write(`  failure XML: ${xml}\n`);
        }
        done(success ? 0 : 1);
      }
    });

    ws.on('error', (err) => {
      process.stdout.write(`  ERROR: ${err.message}\n`);
      if (err.message.includes('ECONNREFUSED')) {
        process.stdout.write(`  → is the SSH tunnel running?\n`);
        process.stdout.write(`    ssh -L 5280:172.19.0.2:5280 -i KEY root@35.212.193.170 -N\n`);
      }
      done(1);
    });

    ws.on('close', (code) => {
      process.stdout.write(`  closed: ${code}\n`);
      resolve();
    });

    setTimeout(() => {
      process.stdout.write(`  TIMEOUT after 15s\n`);
      done(1);
    }, 15000);
  });
}

// ── Negative test: no Client-Cert header → EXTERNAL not offered ─────────────

async function runNegativeTest() {
  process.stdout.write(`\n=== Negative test: no Client-Cert header ===\n`);

  await new Promise((resolve) => {
    let state = 'stream_open';

    const ws = new WebSocket(WS_URL, ['xmpp'], { rejectUnauthorized: false });

    const done = () => { try { ws.close(); } catch (_) {} resolve(); };

    ws.on('open', () => {
      ws.send(
        `<open xmlns='${NS_FRAMING}' from='${FROM_DOM}' to='${TO_DOM}' version='1.0'/>`
      );
    });

    ws.on('message', (raw) => {
      const xml = raw.toString();
      if (state === 'stream_open' && xml.includes('<open')) {
        state = 'features_wait';
        return;
      }
      if (state === 'features_wait' && (xml.includes('stream:features') || xml.includes('<features'))) {
        const externalOffered = xml.includes('EXTERNAL');
        assert(!externalOffered, 'SASL EXTERNAL NOT offered when no Client-Cert header');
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

// ── Main ─────────────────────────────────────────────────────────────────────

await runTest();
await runNegativeTest();

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
