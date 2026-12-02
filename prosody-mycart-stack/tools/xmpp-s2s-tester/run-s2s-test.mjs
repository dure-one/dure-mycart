import { WebSocket } from 'ws';

const ws = new WebSocket('ws://localhost:8181');
const rows = [];

ws.on('open', () => {
  ws.send(JSON.stringify({ action: 'TEST_S2S', targetDomain: 'dure.co', sourceDomain: 'tester.local' }));
});

ws.on('message', (raw) => {
  const msg = JSON.parse(raw.toString());
  rows.push(msg);
  process.stderr.write(`[${msg.status}] ${msg.step}: ${msg.detail}\n`);
  if (msg.step === 'DONE') { ws.close(); }
});

ws.on('close', () => {
  const KEY_STEPS = ['DNS_SRV','DNS_SRV_TLS','STD_TCP','HOST_META','WS_S2S_CONNECT','WS_S2S_FRAMING','WS_S2S_RESPONSE','BOSH_S2S'];
  const summary = KEY_STEPS.map(s => {
    const hit = rows.filter(r => r.step.startsWith(s));
    if (!hit.length) return null;
    const last = hit[hit.length - 1];
    return { step: s, status: last.status, detail: last.detail.slice(0, 120) };
  }).filter(Boolean);
  console.log('\n=== Summary ===');
  for (const r of summary) console.log(`${r.status.padEnd(6)} ${r.step}: ${r.detail}`);
  process.exit(0);
});

ws.on('error', (err) => { console.error('WS error:', err.message); process.exit(1); });
setTimeout(() => { console.error('Timeout'); ws.close(); process.exit(1); }, 60000);
