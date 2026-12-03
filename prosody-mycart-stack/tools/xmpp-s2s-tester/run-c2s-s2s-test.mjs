/**
 * C2S → S2S message delivery test.
 *
 * Connects to dure.co as test@dure.co via C2S WebSocket, then sends a message
 * to test@getonthe.top. This triggers dure.co to establish outgoing S2S to
 * getonthe.top, exercising the full mod_websocket_s2s outbound path.
 *
 * Usage:  node run-c2s-s2s-test.mjs
 */

import { WebSocket } from 'ws';

const C2S_URL   = 'wss://dure.co/xmpp-websocket';
const FROM_USER = 'test';
const FROM_PASS = 'testpass123';
const FROM_DOM  = 'dure.co';
const TO_JID    = 'test@getonthe.top';

const NS_FRAMING = 'urn:ietf:params:xml:ns:xmpp-framing';
const NS_SASL    = 'urn:ietf:params:xml:ns:xmpp-sasl';
const NS_BIND    = 'urn:ietf:params:xml:ns:xmpp-bind';

// SASL PLAIN: \0user\0pass
const saslToken = Buffer.from(`\x00${FROM_USER}\x00${FROM_PASS}`).toString('base64');

let state = 'init';
let msgId = 1;

function log(tag, msg) {
  process.stdout.write(`[${tag.padEnd(12)}] ${msg}\n`);
}

const ws = new WebSocket(C2S_URL, ['xmpp'], { rejectUnauthorized: true });

ws.on('open', () => {
  log('CONNECT', `WebSocket open. Protocol: ${ws.protocol}`);
  state = 'stream_open';
  ws.send(`<open xmlns='${NS_FRAMING}' to='${FROM_DOM}' version='1.0'/>`);
});

ws.on('message', (raw) => {
  const xml = raw.toString();
  log('RX', xml.slice(0, 200));

  switch (state) {
    case 'stream_open':
      if (xml.includes('<open')) {
        state = 'features_wait';
      }
      break;

    case 'features_wait':
      if (xml.includes('<stream:features') || xml.includes('<features')) {
        if (xml.includes('PLAIN')) {
          state = 'sasl_sent';
          log('AUTH', 'Sending SASL PLAIN');
          ws.send(`<auth xmlns='${NS_SASL}' mechanism='PLAIN'>${saslToken}</auth>`);
        } else {
          log('ERROR', 'No SASL PLAIN in features');
          ws.close(); process.exit(1);
        }
      }
      break;

    case 'sasl_sent':
      if (xml.includes('<success')) {
        log('AUTH', 'SASL success — reopening stream');
        state = 'reopen';
        ws.send(`<open xmlns='${NS_FRAMING}' to='${FROM_DOM}' version='1.0'/>`);
      } else if (xml.includes('<failure')) {
        log('ERROR', `SASL failure: ${xml}`);
        ws.close(); process.exit(1);
      }
      break;

    case 'reopen':
      if (xml.includes('<open')) {
        state = 'bind_wait';
      }
      break;

    case 'bind_wait':
      if (xml.includes('<stream:features') || xml.includes('<features')) {
        state = 'bind_sent';
        log('BIND', 'Binding resource');
        ws.send(
          `<iq type='set' id='bind1' xmlns='jabber:client'>` +
          `<bind xmlns='${NS_BIND}'><resource>s2s-tester</resource></bind></iq>`
        );
      }
      break;

    case 'bind_sent':
      if (xml.includes('id=\'bind1\'') || xml.includes('id="bind1"')) {
        const jidMatch = xml.match(/<jid>([^<]+)<\/jid>/);
        const jid = jidMatch ? jidMatch[1] : `${FROM_USER}@${FROM_DOM}/s2s-tester`;
        log('BOUND', `Bound as ${jid}`);
        state = 'msg_sent';
        log('MSG', `Sending message → ${TO_JID}`);
        ws.send(
          `<message xmlns='jabber:client' from='${jid}' to='${TO_JID}' type='chat' id='msg${msgId++}'>` +
          `<body>S2S WebSocket test from dure.co</body></message>`
        );
        // Give server 8s to process S2S establishment, then force-close
        setTimeout(() => {
          log('DONE', 'Message sent. Check server logs for S2S activity. Closing.');
          ws.terminate();
        }, 8000);
      }
      break;

    case 'msg_sent':
      // Catch error bounces or any reply after message was sent
      if (xml.includes('type=\'error\'') || xml.includes('type="error"')) {
        log('S2S-ERR', `S2S delivery failed: ${xml.slice(0, 200)}`);
        ws.terminate(); process.exit(1);
      }
      break;
  }
});

ws.on('error', (err) => { log('ERROR', err.message); process.exit(1); });
ws.on('close',  (code) => { log('CLOSE', `code=${code}`); process.exit(0); });

setTimeout(() => { log('TIMEOUT', '30s exceeded'); ws.terminate(); process.exit(1); }, 30000);
