// Smoke test: verify XMLParser options used in server.js still work in fast-xml-parser v5
import { XMLParser } from 'fast-xml-parser';
import assert from 'node:assert/strict';

const parser = new XMLParser({ ignoreAttributes: false, attributeNamePrefix: '@_' });

// Minimal BOSH <body> response (session creation reply)
const xml = `<body xmlns='http://jabber.org/protocol/httpbind'
  sid='abc123' wait='60' hold='1' ver='1.6'
  xmlns:stream='http://etherx.jabber.org/streams'>
  <stream:features><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'>
    <mechanism>EXTERNAL</mechanism>
  </mechanisms></stream:features>
</body>`;

const parsed = parser.parse(xml);
const body = parsed.body;

assert(body, 'body element missing');
assert.equal(body['@_sid'], 'abc123', 'sid attribute not extracted');
assert.equal(body['@_wait'], '60', 'wait attribute not extracted');

console.log('PASS: XMLParser v5 API compatible with server.js usage');
