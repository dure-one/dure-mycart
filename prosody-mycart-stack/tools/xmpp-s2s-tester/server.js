// XMPP S2S Federation Tester
// Tests: DNS SRV, STARTTLS, XEP-0368 Direct TLS, XEP-0156 host-meta, XEP-0468 WebSocket S2S, BOSH S2S
import { WebSocketServer, WebSocket as WSClient } from 'ws';
import { XMLParser } from 'fast-xml-parser';
import http from 'http';
import dns from 'dns/promises';
import net from 'net';
import tls from 'tls';
import https from 'https';
import { readFileSync } from 'fs';
import { fileURLToPath } from 'url';
import { dirname, join } from 'path';

const PORT = process.env.PORT || 8080;
const __dirname = dirname(fileURLToPath(import.meta.url));
const CONNECT_TIMEOUT_MS = 10000;

const xmlns = {
  streams:  'http://etherx.jabber.org/streams',
  server:   'jabber:server',
  tls:      'urn:ietf:params:xml:ns:xmpp-tls',
  framing:  'urn:ietf:params:xml:ns:xmpp-framing-server',
  dialback: 'jabber:server:dialback',
};

// --- HTTP server (serves index.html + upgrades WebSocket) ---
const httpServer = http.createServer((req, res) => {
  if (req.url === '/' || req.url === '/index.html') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    res.end(readFileSync(join(__dirname, 'index.html')));
  } else {
    res.writeHead(404);
    res.end('Not found');
  }
});

const wss = new WebSocketServer({ server: httpServer });

function send(ws, step, status, detail) {
  if (ws.readyState === 1 /* OPEN */) {
    ws.send(JSON.stringify({ ts: new Date().toISOString(), step, status, detail }));
  }
}

// --- DNS helpers ---
async function resolveSrv(name) {
  try {
    const recs = await dns.resolveSrv(name);
    return recs.sort((a, b) => a.priority - b.priority || a.weight - b.weight);
  } catch {
    return null;
  }
}

// --- TCP + STARTTLS test ---
// Returns a Promise that resolves when test is complete.
function testTcpStarttls(host, port, targetDomain, fromDomain, ws, label) {
  return new Promise((resolve) => {
    send(ws, `${label}_TCP`, 'RUNNING', `Connecting to ${host}:${port}`);

    const socket = net.createConnection({ host, port, timeout: CONNECT_TIMEOUT_MS });
    let buf = '';
    let state = 'init'; // init → stream_open → starttls_sent → tls_proceed → tls_done
    let tlsSock = null;

    function cleanup(reason) {
      socket.destroy();
      if (tlsSock) tlsSock.destroy();
      if (reason) send(ws, `${label}_DONE`, 'INFO', reason);
      resolve();
    }

    socket.once('connect', () => {
      send(ws, `${label}_TCP`, 'PASS', `TCP connected to ${host}:${port}`);
      state = 'stream_open';
      socket.write(
        `<?xml version='1.0'?>` +
        `<stream:stream xmlns='${xmlns.server}' xmlns:stream='${xmlns.streams}' ` +
        `from='${esc(fromDomain)}' to='${esc(targetDomain)}' version='1.0'>`
      );
      send(ws, `${label}_STREAM`, 'SENT', 'jabber:server stream header sent');
    });

    socket.on('data', (chunk) => {
      buf += chunk.toString();
      send(ws, `${label}_DATA`, 'RAW', buf.slice(-500)); // show last 500 chars

      if (state === 'stream_open') {
        if (buf.includes(`<starttls`) && buf.includes(xmlns.tls)) {
          state = 'starttls_sent';
          send(ws, `${label}_STARTTLS`, 'PASS', 'Server advertises STARTTLS');
          socket.write(`<starttls xmlns='${xmlns.tls}'/>`);
          buf = '';
        } else if (buf.includes('<stream:features') && !buf.includes('<starttls')) {
          send(ws, `${label}_STARTTLS`, 'WARN', 'No STARTTLS in stream features');
          detectFeatures(buf, label, ws);
          cleanup('Stream features received but no STARTTLS offered');
        }
      } else if (state === 'starttls_sent') {
        if (buf.includes('<proceed')) {
          state = 'tls_proceed';
          send(ws, `${label}_TLS`, 'RUNNING', 'Upgrading to TLS (STARTTLS proceed)');
          upgradeTls(socket, host, targetDomain, fromDomain, label, ws, resolve);
        } else if (buf.includes('<failure')) {
          send(ws, `${label}_TLS`, 'FAIL', 'Server refused STARTTLS');
          cleanup();
        }
      }
    });

    socket.on('timeout', () => {
      send(ws, `${label}_TCP`, 'FAIL', `TCP connect timed out after ${CONNECT_TIMEOUT_MS}ms`);
      cleanup();
    });

    socket.on('error', (err) => {
      send(ws, `${label}_TCP`, 'FAIL', `Socket error: ${err.message}`);
      cleanup();
    });
  });
}

function upgradeTls(rawSocket, host, targetDomain, fromDomain, label, ws, resolve) {
  const tlsSock = tls.connect(
    { socket: rawSocket, servername: host, rejectUnauthorized: true },
    () => {
      const cert = tlsSock.getPeerCertificate();
      const certInfo = cert && cert.subject
        ? `CN=${cert.subject.CN}, Issuer=${cert.issuer?.O ?? '?'}, Expires=${cert.valid_to}`
        : '(no cert info)';
      send(ws, `${label}_TLS`, 'PASS', `TLS verified. ${certInfo}`);

      // Re-open stream over encrypted channel
      tlsSock.write(
        `<?xml version='1.0'?>` +
        `<stream:stream xmlns='${xmlns.server}' xmlns:stream='${xmlns.streams}' ` +
        `from='${esc(fromDomain)}' to='${esc(targetDomain)}' version='1.0'>`
      );
    }
  );

  let secureBuf = '';
  tlsSock.on('data', (chunk) => {
    secureBuf += chunk.toString();
    send(ws, `${label}_SECURE`, 'RAW', secureBuf.slice(-500));
    if (secureBuf.includes('<stream:features')) {
      detectFeatures(secureBuf, label, ws);
      tlsSock.write('</stream:stream>');
      tlsSock.destroy();
      resolve();
    }
  });

  tlsSock.on('error', (err) => {
    send(ws, `${label}_TLS`, 'FAIL', `TLS error: ${err.message}`);
    resolve();
  });
}

// --- Direct TLS test (XEP-0368) ---
function testDirectTls(host, port, targetDomain, fromDomain, ws) {
  return new Promise((resolve) => {
    const label = 'DIRECT_TLS';
    send(ws, `${label}_CONNECT`, 'RUNNING', `Connecting directly via TLS to ${host}:${port} (XEP-0368)`);

    const tlsSock = tls.connect(
      { host, port, servername: host, rejectUnauthorized: true, timeout: CONNECT_TIMEOUT_MS },
      () => {
        const cert = tlsSock.getPeerCertificate();
        const certInfo = cert?.subject
          ? `CN=${cert.subject.CN}, Issuer=${cert.issuer?.O ?? '?'}, Expires=${cert.valid_to}`
          : '(no cert info)';
        send(ws, `${label}_TLS`, 'PASS', `Direct TLS established. ${certInfo}`);

        tlsSock.write(
          `<?xml version='1.0'?>` +
          `<stream:stream xmlns='${xmlns.server}' xmlns:stream='${xmlns.streams}' ` +
          `from='${esc(fromDomain)}' to='${esc(targetDomain)}' version='1.0'>`
        );
      }
    );

    let buf = '';
    tlsSock.on('data', (chunk) => {
      buf += chunk.toString();
      send(ws, `${label}_DATA`, 'RAW', buf.slice(-500));
      if (buf.includes('<stream:features')) {
        detectFeatures(buf, label, ws);
        tlsSock.write('</stream:stream>');
        tlsSock.destroy();
        resolve();
      }
    });

    tlsSock.on('timeout', () => {
      send(ws, `${label}_CONNECT`, 'FAIL', `Timed out after ${CONNECT_TIMEOUT_MS}ms`);
      resolve();
    });

    tlsSock.on('error', (err) => {
      send(ws, `${label}_CONNECT`, 'FAIL', `TLS error: ${err.message}`);
      resolve();
    });
  });
}

// --- Detect s2s features in stream:features XML ---
function detectFeatures(xml, label, ws) {
  const has = (s) => xml.includes(s);
  const features = [];
  if (has('urn:ietf:params:xml:ns:xmpp-sasl') && has('EXTERNAL')) features.push('SASL EXTERNAL');
  if (has(xmlns.dialback) || has('dialback'))                       features.push('Server Dialback (XEP-0220)');
  if (has('urn:xmpp:bidi'))                                         features.push('Bidirectional (XEP-0288)');
  if (has('compression'))                                           features.push('Compression');
  const status = features.length ? 'PASS' : 'WARN';
  const detail = features.length
    ? `Features: ${features.join(', ')}`
    : 'No recognized s2s auth features (dialback / SASL EXTERNAL) found';
  send(ws, `${label}_FEATURES`, status, detail);
}

// --- XEP-0156: fetch host-meta, find alt-connection endpoints ---
function fetchHostMeta(domain, ws) {
  return new Promise((resolve) => {
    send(ws, 'HOST_META', 'RUNNING', `GET https://${domain}/.well-known/host-meta.json`);
    const req = https.get(
      `https://${domain}/.well-known/host-meta.json`,
      { timeout: 8000, headers: { 'User-Agent': 'xmpp-s2s-tester/1.0', Accept: 'application/json' } },
      (res) => {
        let body = '';
        res.on('data', (c) => { body += c; });
        res.on('end', () => {
          try {
            const data = JSON.parse(body);
            const links = data.links || [];
            const wsS2S   = links.find(l => l.rel === 'urn:xmpp:alt-connections:s2s-websocket')?.href;
            const wsBosh  = links.find(l => l.rel === 'urn:xmpp:alt-connections:s2s-xbosh')?.href;
            const wsC2S   = links.find(l => l.rel === 'urn:xmpp:alt-connections:websocket')?.href;
            const found = [
              wsS2S  && `S2S WebSocket (XEP-0468): ${wsS2S}`,
              wsBosh && `BOSH (XEP-0206): ${wsBosh}`,
              wsC2S  && `C2S WebSocket (XEP-0156): ${wsC2S}`,
            ].filter(Boolean);
            if (found.length) {
              send(ws, 'HOST_META', 'PASS', found.join(' | '));
            } else {
              send(ws, 'HOST_META', 'WARN', 'No XMPP alt-connection links found in host-meta.json');
            }
            resolve({ wsS2S, wsBosh, wsC2S });
          } catch {
            send(ws, 'HOST_META', 'WARN', `Could not parse host-meta.json (${res.statusCode})`);
            resolve({});
          }
        });
      }
    );
    req.on('timeout', () => { req.destroy(); send(ws, 'HOST_META', 'WARN', 'host-meta.json fetch timed out'); resolve({}); });
    req.on('error', (err) => { send(ws, 'HOST_META', 'WARN', `host-meta.json fetch failed: ${err.message}`); resolve({}); });
  });
}

// --- XEP-0468: WebSocket S2S test ---
function testWebSocketS2S(wsUrl, targetDomain, fromDomain, ws) {
  return new Promise((resolve) => {
    send(ws, 'WS_S2S_CONNECT', 'RUNNING', `Connecting to ${wsUrl} (XEP-0468)`);
    let done = false;

    let client;
    try {
      client = new WSClient(wsUrl, ['xmpp'], {
        rejectUnauthorized: true,
        timeout: CONNECT_TIMEOUT_MS,
      });
    } catch (err) {
      send(ws, 'WS_S2S_CONNECT', 'FAIL', `Could not create WebSocket client: ${err.message}`);
      return resolve();
    }

    const timer = setTimeout(() => {
      if (!done) { done = true; client.terminate(); send(ws, 'WS_S2S_CONNECT', 'FAIL', 'WebSocket S2S timed out waiting for XMPP <open> response'); resolve(); }
    }, 15000);

    client.on('open', () => {
      send(ws, 'WS_S2S_CONNECT', 'PASS', `WebSocket upgraded. Protocol: ${client.protocol || '(none)'}`);
      if (client.protocol !== 'xmpp') {
        send(ws, 'WS_S2S_PROTO', 'WARN', `Server did not select "xmpp" subprotocol (got: "${client.protocol}")`);
      }
      const openFrame =
        `<open xmlns='${xmlns.framing}' to='${esc(targetDomain)}' from='${esc(fromDomain)}' version='1.0'/>`;
      send(ws, 'WS_S2S_OPEN', 'SENT', openFrame);
      client.send(openFrame);
    });

    client.on('message', (data) => {
      const xml = data.toString();
      send(ws, 'WS_S2S_RESPONSE', 'RAW', `Server replied: ${xml}`);

      const hasFramingNS = xml.includes(`xmlns='${xmlns.framing}'`) || xml.includes(`xmlns="${xmlns.framing}"`);
      const isOpen   = /^<open[\s/>]/.test(xml.trim()) || xml.includes('<open ');
      const isError  = xml.includes('stream:error') || xml.includes('<close');

      if (isError) {
        send(ws, 'WS_S2S_RESPONSE', 'FAIL', `Server sent error/close: ${xml.slice(0, 200)}`);
      } else if (hasFramingNS && isOpen) {
        send(ws, 'WS_S2S_FRAMING', 'PASS', 'XEP-0468 <open> with framing-server namespace confirmed');
      } else if (hasFramingNS) {
        send(ws, 'WS_S2S_FRAMING', 'PASS', 'XEP-0468 framing namespace confirmed');
      } else {
        send(ws, 'WS_S2S_RESPONSE', 'WARN', `Unexpected response (no framing NS): ${xml.slice(0, 200)}`);
      }

      // Detect features in subsequent messages
      if (xml.includes('<stream:features')) {
        detectFeatures(xml, 'WS_S2S', ws);
      }
      if (!done) {
        done = true;
        clearTimeout(timer);
        client.send(`<close xmlns='${xmlns.framing}'/>`);
        client.close();
        resolve();
      }
    });

    client.on('error', (err) => {
      clearTimeout(timer);
      if (!done) { done = true; send(ws, 'WS_S2S_CONNECT', 'FAIL', `WebSocket error: ${err.message}`); resolve(); }
    });

    client.on('close', (code, reason) => {
      clearTimeout(timer);
      if (!done) { done = true; send(ws, 'WS_S2S_CONNECT', 'WARN', `WebSocket closed early: ${code} ${reason}`); resolve(); }
    });
  });
}

// --- BOSH S2S test (custom non-standard endpoint, e.g. https://domain/s2s-bosh) ---
const boshXmlParser = new XMLParser({ ignoreAttributes: false, attributeNamePrefix: '@_' });

async function postBosh(boshUrl, xmlPayload) {
  return new Promise((resolve, reject) => {
    const url = new URL(boshUrl);
    const body = Buffer.from(xmlPayload, 'utf8');
    const options = {
      hostname: url.hostname,
      port: url.port || (url.protocol === 'https:' ? 443 : 80),
      path: url.pathname + url.search,
      method: 'POST',
      headers: {
        'Content-Type': 'text/xml; charset=utf-8',
        'Content-Length': body.length,
        Accept: 'text/xml',
        'User-Agent': 'xmpp-s2s-tester/1.0',
      },
      timeout: 10000,
      rejectUnauthorized: true,
    };
    const proto = url.protocol === 'https:' ? tls : http;
    const req = (url.protocol === 'https:' ? https : http).request(options, (res) => {
      let data = '';
      res.on('data', (c) => { data += c; });
      res.on('end', () => resolve({ status: res.statusCode, body: data }));
    });
    req.on('timeout', () => { req.destroy(); reject(new Error('BOSH request timed out')); });
    req.on('error', reject);
    req.write(body);
    req.end();
  });
}

function testBoshS2S(boshUrl, targetDomain, fromDomain, ws) {
  return new Promise(async (resolve) => {
    const xmlns_bosh  = 'http://jabber.org/protocol/httpbind';
    const xmlns_xbosh = 'urn:xmpp:xbosh';

    const rid0 = Math.floor(Math.random() * 1_000_000) + 1;

    // Step 1: Session creation
    send(ws, 'BOSH_S2S_SESSION', 'RUNNING', `POST ${boshUrl} (session create)`);
    let res;
    try {
      res = await postBosh(boshUrl,
        `<body xmlns='${xmlns_bosh}' xmlns:xmpp='${xmlns_xbosh}'` +
        ` from='${esc(fromDomain)}' to='${esc(targetDomain)}'` +
        ` rid='${rid0}' wait='5' hold='1'` +
        ` xmpp:version='1.0'/>`
      );
    } catch (err) {
      send(ws, 'BOSH_S2S_SESSION', 'FAIL', `HTTP error: ${err.message}`);
      return resolve();
    }

    if (res.status !== 200) {
      send(ws, 'BOSH_S2S_SESSION', 'FAIL', `HTTP ${res.status}: ${res.body.slice(0, 300)}`);
      return resolve();
    }

    let parsed;
    try { parsed = boshXmlParser.parse(res.body); } catch {
      send(ws, 'BOSH_S2S_SESSION', 'FAIL', `XML parse error: ${res.body.slice(0, 300)}`);
      return resolve();
    }

    const body = parsed.body || parsed['body'];
    const sid = body?.['@_sid'];
    if (!sid) {
      send(ws, 'BOSH_S2S_SESSION', 'FAIL', `No sid in response: ${res.body.slice(0, 300)}`);
      return resolve();
    }
    send(ws, 'BOSH_S2S_SESSION', 'PASS', `Session created. sid=${sid}`);

    // Step 2: Stream features (xmpp:restart)
    send(ws, 'BOSH_S2S_FEATURES', 'RUNNING', 'Requesting stream features via xmpp:restart');
    try {
      res = await postBosh(boshUrl,
        `<body xmlns='${xmlns_bosh}' xmlns:xmpp='${xmlns_xbosh}'` +
        ` rid='${rid0 + 1}' sid='${esc(sid)}'` +
        ` to='${esc(targetDomain)}' xmpp:restart='true'/>`
      );
    } catch (err) {
      send(ws, 'BOSH_S2S_FEATURES', 'FAIL', `HTTP error: ${err.message}`);
      return resolve();
    }
    send(ws, 'BOSH_S2S_FEATURES', res.status === 200 ? 'PASS' : 'FAIL',
      res.status === 200 ? `Features response (${res.body.length}B): ${res.body.slice(0, 400)}` : `HTTP ${res.status}`);

    // Step 3: Send dialback db:result
    send(ws, 'BOSH_S2S_DIALBACK', 'RUNNING', 'Sending Server Dialback db:result probe');
    const streamId = sid; // use sid as stream id proxy
    const dbKey   = `tester-key-${Date.now()}`; // not a real valid key; tests reachability
    try {
      res = await postBosh(boshUrl,
        `<body xmlns='${xmlns_bosh}' rid='${rid0 + 2}' sid='${esc(sid)}'>` +
        `<db:result xmlns:db='${xmlns.dialback}'` +
        ` from='${esc(fromDomain)}' to='${esc(targetDomain)}'>${esc(dbKey)}</db:result>` +
        `</body>`
      );
    } catch (err) {
      send(ws, 'BOSH_S2S_DIALBACK', 'FAIL', `HTTP error: ${err.message}`);
      return resolve();
    }
    send(ws, 'BOSH_S2S_DIALBACK', res.status === 200 ? 'PASS' : 'WARN',
      res.status === 200 ? `Dialback response: ${res.body.slice(0, 300)}` : `HTTP ${res.status}`);

    // Step 4: Terminate session
    send(ws, 'BOSH_S2S_TERM', 'RUNNING', 'Terminating BOSH session');
    try {
      res = await postBosh(boshUrl,
        `<body xmlns='${xmlns_bosh}' rid='${rid0 + 3}' sid='${esc(sid)}' type='terminate'/>`
      );
      send(ws, 'BOSH_S2S_TERM', 'PASS', `Session terminated (HTTP ${res.status})`);
    } catch (err) {
      send(ws, 'BOSH_S2S_TERM', 'WARN', `Terminate request failed: ${err.message}`);
    }

    resolve();
  });
}

// --- Main test runner ---
async function runTests(targetDomain, fromDomain, ws) {
  send(ws, 'START', 'INFO', `Testing S2S federation for ${targetDomain} (from: ${fromDomain})`);

  // 1. Standard SRV (_xmpp-server._tcp) — XEP-0238 / RFC 6120
  let stdHost = targetDomain, stdPort = 5269;
  send(ws, 'DNS_SRV', 'RUNNING', `_xmpp-server._tcp.${targetDomain}`);
  const stdSrv = await resolveSrv(`_xmpp-server._tcp.${targetDomain}`);
  if (stdSrv?.length) {
    stdHost = stdSrv[0].name;
    stdPort = stdSrv[0].port;
    send(ws, 'DNS_SRV', 'PASS',
      `${stdSrv.length} record(s). Best: ${stdHost}:${stdPort} ` +
      `(prio=${stdSrv[0].priority} weight=${stdSrv[0].weight})`);
  } else {
    send(ws, 'DNS_SRV', 'WARN', `No _xmpp-server._tcp records. Falling back to ${targetDomain}:5269`);
  }

  // 2. Direct TLS SRV (_xmpps-server._tcp) — XEP-0368
  send(ws, 'DNS_SRV_TLS', 'RUNNING', `_xmpps-server._tcp.${targetDomain} (XEP-0368)`);
  const tlsSrv = await resolveSrv(`_xmpps-server._tcp.${targetDomain}`);
  let directTlsHost = null, directTlsPort = null;
  if (tlsSrv?.length) {
    directTlsHost = tlsSrv[0].name;
    directTlsPort = tlsSrv[0].port;
    send(ws, 'DNS_SRV_TLS', 'PASS',
      `${tlsSrv.length} record(s). Best: ${directTlsHost}:${directTlsPort} ` +
      `(prio=${tlsSrv[0].priority})`);
  } else {
    send(ws, 'DNS_SRV_TLS', 'WARN', 'No _xmpps-server._tcp records (XEP-0368 not advertised)');
  }

  // 3. Standard STARTTLS path
  await testTcpStarttls(stdHost, stdPort, targetDomain, fromDomain, ws, 'STD');

  // 4. Direct TLS path (XEP-0368), if SRV found
  if (directTlsHost) {
    await testDirectTls(directTlsHost, directTlsPort, targetDomain, fromDomain, ws);
  }

  // 5. XEP-0156 host-meta discovery
  const { wsS2S, wsBosh } = await fetchHostMeta(targetDomain, ws);

  // 6. XEP-0468 WebSocket S2S, if endpoint discovered
  if (wsS2S) {
    await testWebSocketS2S(wsS2S, targetDomain, fromDomain, ws);
  } else {
    send(ws, 'WS_S2S', 'SKIP', 'No S2S WebSocket endpoint in host-meta — skipping XEP-0468 test');
  }

  // 7. BOSH S2S (non-standard), if s2s-bosh endpoint found in host-meta
  // Looks for a BOSH link whose href contains "s2s-bosh" (distinguishes it from C2S /http-bind)
  const boshS2SUrl = wsBosh && wsBosh.includes('s2s-bosh') ? wsBosh : null;
  if (boshS2SUrl) {
    await testBoshS2S(boshS2SUrl, targetDomain, fromDomain, ws);
  } else {
    send(ws, 'BOSH_S2S', 'SKIP', 'No /s2s-bosh endpoint in host-meta — skipping BOSH S2S test');
  }

  send(ws, 'DONE', 'INFO', `All tests complete for ${targetDomain}`);
}

// --- XML attribute escaping ---
function esc(s) {
  return String(s)
    .replace(/&/g, '&amp;')
    .replace(/'/g, '&apos;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

// --- WebSocket handler ---
wss.on('connection', (ws) => {
  ws.on('message', (raw) => {
    let msg;
    try { msg = JSON.parse(raw); } catch { return send(ws, 'ERROR', 'FAIL', 'Invalid JSON'); }

    const { action, targetDomain, sourceDomain } = msg;
    if (action !== 'TEST_S2S' || !targetDomain) {
      return send(ws, 'ERROR', 'FAIL', 'Send { action:"TEST_S2S", targetDomain:"...", sourceDomain:"..." }');
    }

    const from = sourceDomain || 'tester.local';
    runTests(targetDomain.trim().toLowerCase(), from.trim().toLowerCase(), ws)
      .catch((err) => send(ws, 'ERROR', 'FAIL', `Unhandled error: ${err.message}`));
  });
});

httpServer.listen(PORT, () => {
  console.log(`XMPP S2S Tester: http://localhost:${PORT}`);
  console.log(`WebSocket:        ws://localhost:${PORT}`);
});
