/**
 * Reverse BOSH S2S test: connect to getonthe.top C2S via WebSocket,
 * send message to test@dure.co — triggers getonthe.top→dure.co outbound BOSH S2S.
 * If getonthe.top can't deliver (S2S fails), error bounce is received.
 */
import { WebSocket } from 'ws';

const C2S_URL   = 'wss://getonthe.top/xmpp-websocket';
const FROM_USER = 'test';
const FROM_PASS = 'testpass123';
const FROM_DOM  = 'getonthe.top';
const TO_JID    = 'test@dure.co';

const NS_FRAMING = 'urn:ietf:params:xml:ns:xmpp-framing';
const NS_SASL    = 'urn:ietf:params:xml:ns:xmpp-sasl';
const NS_BIND    = 'urn:ietf:params:xml:ns:xmpp-bind';

const saslToken = Buffer.from(`\x00${FROM_USER}\x00${FROM_PASS}`).toString('base64');

let state = 'init';
let msgId = `rev-s2s-${Date.now()}`;

function log(tag, msg) { process.stdout.write(`[${tag.padEnd(12)}] ${msg}\n`); }

const ws = new WebSocket(C2S_URL, ['xmpp'], { rejectUnauthorized: true });

ws.on('open', () => {
  log('CONNECT', `open`);
  state = 'stream_open';
  ws.send(`<open xmlns='${NS_FRAMING}' to='${FROM_DOM}' version='1.0'/>`);
});

ws.on('message', (raw) => {
  const xml = raw.toString();
  log('RX', xml.slice(0, 300));
  switch (state) {
    case 'stream_open':
      if (xml.includes('<open')) state = 'features_wait';
      break;
    case 'features_wait':
      if (xml.includes('PLAIN')) {
        state = 'sasl_sent';
        log('AUTH', 'SASL PLAIN');
        ws.send(`<auth xmlns='${NS_SASL}' mechanism='PLAIN'>${saslToken}</auth>`);
      } else { log('ERROR','No PLAIN'); ws.close(); process.exit(1); }
      break;
    case 'sasl_sent':
      if (xml.includes('<success')) {
        log('AUTH', 'success');
        state = 'reopen';
        ws.send(`<open xmlns='${NS_FRAMING}' to='${FROM_DOM}' version='1.0'/>`);
      } else if (xml.includes('<failure')) { log('AUTH-FAIL', xml); ws.close(); process.exit(1); }
      break;
    case 'reopen':
      if (xml.includes('<open')) state = 'bind_wait';
      break;
    case 'bind_wait':
      if (xml.includes('stream:features') || xml.includes('<features')) {
        state = 'bind_sent';
        ws.send(`<iq type='set' id='bind1' xmlns='jabber:client'><bind xmlns='${NS_BIND}'><resource>rev-tester</resource></bind></iq>`);
      }
      break;
    case 'bind_sent':
      if (xml.includes("'bind1'") || xml.includes('"bind1"')) {
        const jidMatch = xml.match(/<jid>([^<]+)<\/jid>/);
        const jid = jidMatch ? jidMatch[1] : `${FROM_USER}@${FROM_DOM}/rev-tester`;
        log('BOUND', jid);
        state = 'msg_sent';
        log('MSG', `Sending to ${TO_JID}`);
        ws.send(`<message xmlns='jabber:client' from='${jid}' to='${TO_JID}' type='chat' id='${msgId}'><body>Reverse BOSH S2S test ${msgId}</body></message>`);
        setTimeout(() => { log('DONE', 'done'); ws.terminate(); }, 10000);
      }
      break;
    case 'msg_sent':
      if (xml.includes('type=\'error\'') || xml.includes('type="error"')) {
        log('S2S-ERR', xml.slice(0, 300));
        ws.terminate(); process.exit(1);
      }
      break;
  }
});

ws.on('error', (err) => { log('WS-ERR', err.message); process.exit(1); });
ws.on('close', (code) => { log('CLOSE', `code=${code}`); process.exit(0); });
setTimeout(() => { log('TIMEOUT', '20s'); ws.terminate(); process.exit(1); }, 20000);
