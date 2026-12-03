/**
 * TDD test: S2S over BOSH — inbound features + dialback + bidi
 *
 * Tests mod_bosh_s2s.lua responds correctly to BOSH S2S session requests:
 *   1. Features advertised: <dialback> + <bidi> (no SASL EXTERNAL)
 *   2. <db:result> not immediately terminated
 *   3. <bidi/> element accepted without terminate
 *
 * Usage:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   node test-bosh-s2s.mjs [--bosh-url http://localhost:15280/s2s-bosh]
 *                           [--from-domain getonthe.top]
 *                           [--to-domain dure.co]
 */

const args = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };

const BOSH_URL  = getArg('--bosh-url',     'http://localhost:15280/s2s-bosh');
const FROM_DOM  = getArg('--from-domain',  'getonthe.top');
const TO_DOM    = getArg('--to-domain',    'dure.co');

const NS_BOSH     = 'http://jabber.org/protocol/httpbind';
const NS_DIALBACK = 'jabber:server:dialback';
const NS_BIDI     = 'urn:xmpp:bidi';

let passed = 0, failed = 0;
function assert(cond, msg) {
  if (cond) { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
  else       { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
}

function boshPost(body) {
  return fetch(BOSH_URL, {
    method: 'POST',
    headers: { 'Content-Type': 'text/xml; charset=utf-8' },
    body,
  });
}

function extractSid(xml) {
  const m = xml.match(/\bsid=['"]([^'"]+)['"]/);
  return m ? m[1] : null;
}

// ── Test 1: initial POST → features with dialback + bidi ─────────────────────

async function testFeatures() {
  process.stdout.write(`\n=== Test: BOSH session init → stream:features ===\n`);
  process.stdout.write(`BOSH URL: ${BOSH_URL}\n`);
  process.stdout.write(`from: ${FROM_DOM} → to: ${TO_DOM}\n\n`);

  let res, xml;
  try {
    res = await Promise.race([
      boshPost(
        `<body xmlns='${NS_BOSH}' xmlns:xmpp='urn:xmpp:xbosh'` +
        ` to='${TO_DOM}' from='${FROM_DOM}'` +
        ` rid='100000' wait='5' hold='1' xmpp:version='1.0'/>`
      ),
      new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 10000)),
    ]);
    xml = await res.text();
    process.stdout.write(`  RX: ${xml.slice(0, 400)}\n`);
  } catch (err) {
    process.stdout.write(`  ERROR: ${err.message}\n`);
    failed += 3; return null;
  }

  const sid = extractSid(xml);
  assert(sid !== null,                   'response has sid attribute');
  assert(xml.includes('dialback'),       '<dialback> in stream:features');
  assert(xml.includes('bidi'),           '<bidi> in stream:features (XEP-0288)');
  assert(!xml.includes('EXTERNAL'),      'SASL EXTERNAL NOT offered');
  assert(xml.includes('terminate') === false || !xml.includes('type=\'terminate\''),
                                         'response not a terminate');

  return sid;
}

// ── Test 2: <db:result> not immediately terminated ────────────────────────────

async function testDialbackAccepted(sid) {
  process.stdout.write(`\n=== Test: <db:result> accepted (not terminated) ===\n`);
  if (!sid) { process.stdout.write(`  SKIP  no sid from previous test\n`); failed++; return; }

  const fakeKey = 'test-bosh-dialback-key-' + Date.now();
  let res, xml;
  try {
    res = await Promise.race([
      boshPost(
        `<body xmlns='${NS_BOSH}' sid='${sid}' rid='100001'>` +
        `<db:result xmlns:db='${NS_DIALBACK}' from='${FROM_DOM}' to='${TO_DOM}'>${fakeKey}</db:result>` +
        `</body>`
      ),
      new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 12000)),
    ]);
    xml = await res.text();
    process.stdout.write(`  RX: ${xml.slice(0, 400)}\n`);
  } catch (err) {
    process.stdout.write(`  ERROR: ${err.message}\n`);
    failed++; return;
  }

  // A terminate response means dialback was rejected immediately
  const terminated = xml.includes("type='terminate'") || xml.includes('type="terminate"');
  assert(!terminated, '<db:result> not immediately rejected (no terminate)');
}

// ── Test 3: <bidi/> accepted ──────────────────────────────────────────────────

async function testBidiAccepted() {
  process.stdout.write(`\n=== Test: <bidi/> element accepted ===\n`);

  // Open a fresh session for this test
  let res, xml, sid;
  try {
    res = await Promise.race([
      boshPost(
        `<body xmlns='${NS_BOSH}' xmlns:xmpp='urn:xmpp:xbosh'` +
        ` to='${TO_DOM}' from='${FROM_DOM}'` +
        ` rid='200000' wait='5' hold='1' xmpp:version='1.0'/>`
      ),
      new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 10000)),
    ]);
    xml = await res.text();
    sid = extractSid(xml);
    if (!sid || xml.includes("type='terminate'")) {
      assert(false, '<bidi> in features (prerequisite for this test)');
      return;
    }
    if (!xml.includes('bidi')) {
      assert(false, '<bidi> in features (prerequisite)');
      return;
    }
  } catch (err) {
    process.stdout.write(`  ERROR: ${err.message}\n`);
    failed++; return;
  }

  try {
    res = await Promise.race([
      boshPost(
        `<body xmlns='${NS_BOSH}' sid='${sid}' rid='200001'>` +
        `<bidi xmlns='${NS_BIDI}'/>` +
        `</body>`
      ),
      new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 8000)),
    ]);
    xml = await res.text();
    process.stdout.write(`  RX: ${xml.slice(0, 400)}\n`);
  } catch (err) {
    process.stdout.write(`  ERROR: ${err.message}\n`);
    failed++; return;
  }

  const terminated = xml.includes("type='terminate'") || xml.includes('type="terminate"');
  assert(!terminated, '<bidi/> sent without terminate (accepted)');
}

// ── Main ──────────────────────────────────────────────────────────────────────

const sid = await testFeatures();
await testDialbackAccepted(sid);
await testBidiAccepted();

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
