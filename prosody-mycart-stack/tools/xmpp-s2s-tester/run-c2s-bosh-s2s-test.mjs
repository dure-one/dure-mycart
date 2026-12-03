/**
 * C2S BOSH → S2S test.
 *
 * Connects to dure.co as test@dure.co via C2S BOSH (/http-bind, XEP-0206),
 * then sends a message to test@getonthe.top. This triggers dure.co to
 * establish outgoing S2S to getonthe.top (via BOSH S2S if advertised).
 *
 * Usage:
 *   ssh -f -L 15280:172.19.0.2:5280 root@35.212.193.170 sleep 60
 *   node run-c2s-bosh-s2s-test.mjs [--bosh-url http://localhost:15280/http-bind]
 *                                   [--user test] [--pass testpass123]
 *                                   [--from-domain dure.co]
 *                                   [--to-jid test@getonthe.top]
 */

const args   = process.argv.slice(2);
const getArg = (flag, def) => { const i = args.indexOf(flag); return i >= 0 ? args[i+1] : def; };

const BOSH_URL  = getArg('--bosh-url',    'http://localhost:15280/http-bind');
const FROM_USER = getArg('--user',        'test');
const FROM_PASS = getArg('--pass',        'testpass123');
const FROM_DOM  = getArg('--from-domain', 'dure.co');
const TO_JID    = getArg('--to-jid',      'test@getonthe.top');

const NS_BOSH  = 'http://jabber.org/protocol/httpbind';
const NS_SASL  = 'urn:ietf:params:xml:ns:xmpp-sasl';
const NS_BIND  = 'urn:ietf:params:xml:ns:xmpp-bind';

const saslToken = Buffer.from(`\x00${FROM_USER}\x00${FROM_PASS}`).toString('base64');

let passed = 0, failed = 0;
function assert(cond, msg) {
  if (cond) { process.stdout.write(`  PASS  ${msg}\n`); passed++; }
  else       { process.stdout.write(`  FAIL  ${msg}\n`); failed++; }
}
function log(tag, msg) {
  process.stdout.write(`[${tag.padEnd(12)}] ${msg}\n`);
}

function boshPost(body) {
  return fetch(BOSH_URL, {
    method: 'POST',
    headers: { 'Content-Type': 'text/xml; charset=utf-8' },
    body,
  });
}

function withTimeout(promise, ms, label) {
  return Promise.race([
    promise,
    new Promise((_, rej) => setTimeout(() => rej(new Error(`timeout: ${label}`)), ms)),
  ]);
}

function extractAttr(xml, attr) {
  const m = xml.match(new RegExp(`\\b${attr}=['"]([^'"]+)['"]`));
  return m ? m[1] : null;
}

// ── Main flow ──────────────────────────────────────────────────────────────────

log('CONFIG', `BOSH: ${BOSH_URL}  user: ${FROM_USER}@${FROM_DOM}  to: ${TO_JID}`);

let sid, rid;

// Step 1: open BOSH session (XEP-0206 stream open)
process.stdout.write('\n=== Step 1: Open C2S BOSH session ===\n');
{
  rid = 100000;
  let res, xml;
  try {
    res = await withTimeout(
      boshPost(
        `<body xmlns='${NS_BOSH}' xmlns:xmpp='urn:xmpp:xbosh'` +
        ` to='${FROM_DOM}' version='1.0'` +
        ` rid='${rid}' wait='5' hold='1' xmpp:version='1.0'/>`
      ),
      12000, 'session open'
    );
    xml = await res.text();
    log('RX', xml.slice(0, 300));
  } catch (err) {
    log('ERROR', err.message); process.exit(1);
  }
  sid = extractAttr(xml, 'sid');
  assert(sid !== null,            'BOSH session created (sid present)');
  assert(xml.includes('PLAIN'),   'SASL PLAIN offered');
  assert(!xml.includes('terminate'), 'session not terminated');
  if (!sid) { log('FATAL', 'no sid — cannot continue'); process.exit(1); }
}

// Step 2: SASL PLAIN auth
process.stdout.write('\n=== Step 2: SASL PLAIN auth ===\n');
{
  rid++;
  let res, xml;
  try {
    res = await withTimeout(
      boshPost(
        `<body xmlns='${NS_BOSH}' sid='${sid}' rid='${rid}'>` +
        `<auth xmlns='${NS_SASL}' mechanism='PLAIN'>${saslToken}</auth>` +
        `</body>`
      ),
      10000, 'sasl'
    );
    xml = await res.text();
    log('RX', xml.slice(0, 300));
  } catch (err) {
    log('ERROR', err.message); failed++; process.exit(1);
  }
  assert(xml.includes('<success'), 'SASL success');
  if (!xml.includes('<success')) {
    log('FATAL', 'auth failed — cannot continue'); process.exit(1);
  }
}

// Step 3: stream restart
process.stdout.write('\n=== Step 3: Stream restart ===\n');
{
  rid++;
  let res, xml;
  try {
    res = await withTimeout(
      boshPost(
        `<body xmlns='${NS_BOSH}' xmlns:xmpp='urn:xmpp:xbosh'` +
        ` sid='${sid}' rid='${rid}' xmpp:restart='true' to='${FROM_DOM}'/>`
      ),
      10000, 'restart'
    );
    xml = await res.text();
    log('RX', xml.slice(0, 300));
  } catch (err) {
    log('ERROR', err.message); failed++; process.exit(1);
  }
  assert(xml.includes('bind') || xml.includes('session'), 'bind/session features after restart');
}

// Step 4: resource bind
process.stdout.write('\n=== Step 4: Resource bind ===\n');
let boundJid;
{
  rid++;
  let res, xml;
  try {
    res = await withTimeout(
      boshPost(
        `<body xmlns='${NS_BOSH}' sid='${sid}' rid='${rid}'>` +
        `<iq type='set' id='bind1' xmlns='jabber:client'>` +
        `<bind xmlns='${NS_BIND}'><resource>bosh-s2s-tester</resource></bind>` +
        `</iq></body>`
      ),
      10000, 'bind'
    );
    xml = await res.text();
    log('RX', xml.slice(0, 300));
  } catch (err) {
    log('ERROR', err.message); failed++; process.exit(1);
  }
  const jidMatch = xml.match(/<jid>([^<]+)<\/jid>/);
  boundJid = jidMatch ? jidMatch[1] : null;
  assert(boundJid !== null, `resource bound (jid: ${boundJid})`);
  if (!boundJid) { log('FATAL', 'bind failed'); process.exit(1); }
  log('BOUND', `Bound as ${boundJid}`);
}

// Step 5: send message → triggers S2S
process.stdout.write('\n=== Step 5: Send message → triggers S2S ===\n');
{
  rid++;
  const msgId = `bosh-c2s-s2s-${Date.now()}`;
  let res, xml;
  try {
    res = await withTimeout(
      boshPost(
        `<body xmlns='${NS_BOSH}' sid='${sid}' rid='${rid}'>` +
        `<message to='${TO_JID}' type='chat' id='${msgId}' xmlns='jabber:client'>` +
        `<body>BOSH C2S S2S test ${msgId}</body>` +
        `</message></body>`
      ),
      8000, 'send message'
    );
    xml = await res.text();
    log('RX', xml.slice(0, 200));
  } catch (err) {
    log('ERROR', err.message); failed++; process.exit(1);
  }
  assert(!xml.includes('type=\'error\'') && !xml.includes('type="error"'),
    `message to ${TO_JID} not error`);
  log('MSG', `Sent → ${TO_JID}  id=${msgId}`);
}

// Step 6: terminate session
{
  rid++;
  boshPost(
    `<body xmlns='${NS_BOSH}' sid='${sid}' rid='${rid}' type='terminate'/>`
  ).catch(() => {});
  log('DONE', 'Session terminated. Check server logs for outbound S2S activity.');
}

process.stdout.write(`\n=== Results: ${passed} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
