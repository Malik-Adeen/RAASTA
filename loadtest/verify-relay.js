// Checks that live events reach every WebSocket whichever API replica it sits on
// (relay/relay.go). Run with 2+ replicas:
//   docker compose run --rm -e BASE_URL=https://<api> k6 run verify-relay.js
// 8 public tracking sockets watch one parcel on the road; its rider sends PINGS
// location pings, which the load balancer spreads over the replicas. Every socket
// must get every ping (ws_location_per_socket min == PINGS).
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend } from 'k6/metrics';
import { WebSocket } from 'k6/websockets';

const BASE = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '');
const API = `${BASE}/api/v1`;
const WS_URL = `${BASE.replace(/^http/, 'ws')}/ws`;
const PASSWORD = __ENV.PASSWORD || 'raasta-demo-123';
const SOCKETS = 8;
const PINGS = 20;

const perSocket = new Trend('ws_location_per_socket');

export const options = {
  scenarios: {
    watch: { executor: 'per-vu-iterations', vus: SOCKETS, iterations: 1, exec: 'watch', maxDuration: '2m' },
    ping: { executor: 'per-vu-iterations', vus: 1, iterations: 1, exec: 'ping', startTime: '5s', maxDuration: '2m' },
  },
  thresholds: { ws_location_per_socket: [`min>=${PINGS}`] },
};

function login(email) {
  const r = http.post(`${API}/auth/login`, JSON.stringify({ email, password: PASSWORD }), { headers: { 'Content-Type': 'application/json' } });
  if (r.status !== 200) throw new Error(`login ${email}: ${r.status}`);
  return r.json('token');
}

export function setup() {
  const disp = login('dispatch@raasta.pk');
  const h = { headers: { Authorization: `Bearer ${disp}` } };
  const order = http.get(`${API}/orders?status=in_transit,out_for_delivery,picked_up&limit=50`, h).json('items')
    .find((o) => o.riderId);
  const rider = http.get(`${API}/riders`, h).json('items').find((r) => r.id === order.riderId);
  // Seeded rider emails are the name in lower case with dots (backend/cmd/seed).
  const email = `${rider.name.toLowerCase().split(/\s+/).join('.')}@raasta.pk`;
  console.log(`order ${order.trackingId} rider ${email}`);
  return { trackingId: order.trackingId, orderId: order.id, from: order.pickup, riderToken: login(email) };
}

export function watch(data) {
  let n = 0;
  const ws = new WebSocket(`${WS_URL}?trackingId=${encodeURIComponent(data.trackingId)}`);
  ws.addEventListener('message', (e) => {
    try { if (JSON.parse(e.data).type === 'rider.location') n++; } catch (_) { /* ignore */ }
  });
  ws.addEventListener('open', () => setTimeout(() => { perSocket.add(n); console.log(`socket ${__VU}: ${n}/${PINGS}`); ws.close(); }, 50000));
}

export function ping(data) {
  const h = { headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${data.riderToken}` } };
  for (let i = 0; i < PINGS; i++) {
    const r = http.post(`${API}/riders/me/location`,
      JSON.stringify({ lat: data.from.lat + i * 0.0005, lng: data.from.lng + i * 0.0005, orderId: data.orderId }), h);
    check(r, { 'ping 2xx': (x) => x.status >= 200 && x.status < 300 });
    sleep(1.5);
  }
}
