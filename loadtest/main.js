// Raasta load test (k6). Not part of the product: it drives the real API from outside.
// See docs/09-load-testing.md. Run through loadtest/run.sh (k6 + InfluxDB + Grafana in Docker).
//
//   PROFILE=smoke|demo|load|stress   (default smoke)
//   BASE_URL                  API origin, e.g. http://localhost:8080 or https://<api>
//   WS_URL                    WebSocket URL, default BASE_URL with ws(s):// + /ws
//
// Every account logs in ONCE in setup() and the tokens are shared by all VUs,
// because sign-in is rate limited (LOGIN_RATE_PER_MIN, default 10 per IP).

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Counter } from 'k6/metrics';
import { WebSocket } from 'k6/websockets';

const BASE = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '');
const API = `${BASE}/api/v1`;
const WS_URL = __ENV.WS_URL || `${BASE.replace(/^http/, 'ws')}/ws`;
const PROFILE = __ENV.PROFILE || 'smoke';
const PASSWORD = __ENV.PASSWORD || 'raasta-demo-123';

const DISPATCHER = 'dispatch@raasta.pk';
const CUSTOMER = 'ayesha.khan@raasta.pk';
const RIDERS = [
  'imran.qureshi', 'usman.tariq', 'hira.javed', 'faisal.mehmood', 'kamran.akhtar',
  'ali.haider', 'zainab.raza', 'saad.iqbal', 'hamza.yousaf',
].map((r) => `${r}@raasta.pk`);

// A few small photos from fixtures/k6-photos (open() copies them into every VU, so keep it small).
const PHOTOS = ['gen-115.jpg', 'gen-117.jpg', 'gen-121.jpg', 'gen-122.jpg', 'gen-127.jpg', 'real-13.jpg']
  .map((f) => open(`./fixtures/k6-photos/${f}`, 'b'));

// Server event `ts` -> time the client got it. Same clock when run on one machine.
const wsEventLatency = new Trend('ws_event_latency', true);
const wsEvents = new Counter('ws_events');
const deliveries = new Counter('deliveries_completed');

// Islamabad area centres (same as backend/internal/geo/gazetteer.go) for booking pickups/drops.
const AREAS = [
  ['F-6', 33.7294, 73.0745], ['F-7', 33.7215, 73.056], ['F-8', 33.709, 73.036], ['F-10', 33.697, 73.012],
  ['G-9', 33.6925, 73.035], ['G-10', 33.683, 73.012], ['G-11', 33.668, 72.993], ['Blue Area', 33.71, 73.06],
  ['I-8', 33.668, 73.075], ['I-10', 33.648, 73.03], ['E-11', 33.701, 72.976], ['Satellite Town', 33.638, 73.069],
];

const PROFILES = {
  // One of each, 30 s: proves every path works before a bigger run.
  smoke: {
    browse: { executor: 'constant-vus', vus: 1, duration: '30s' },
    track: { executor: 'constant-vus', vus: 1, duration: '30s' },
    riders: { executor: 'constant-vus', vus: 1, duration: '30s' },
    book: { executor: 'per-vu-iterations', vus: 1, iterations: 1, maxDuration: '2m' },
  },
  // Gentle background traffic for the live demo: map markers move, orders flow.
  demo: {
    browse: { executor: 'constant-vus', vus: 3, duration: __ENV.DURATION || '15m' },
    track: { executor: 'constant-vus', vus: 5, duration: __ENV.DURATION || '15m' },
    riders: { executor: 'constant-vus', vus: 9, duration: __ENV.DURATION || '15m' },
    book: { executor: 'constant-vus', vus: 2, duration: __ENV.DURATION || '15m' },
  },
  // The NFR1 run (about 230 VUs at peak, 6 min). Keep total near 200 from one laptop.
  load: {
    browse: { executor: 'ramping-vus', startVUs: 0, stages: [
      { duration: '1m', target: 50 }, { duration: '1m', target: 100 }, { duration: '3m', target: 100 }, { duration: '1m', target: 0 },
    ] },
    track: { executor: 'ramping-vus', startVUs: 0, stages: [
      { duration: '1m', target: 40 }, { duration: '1m', target: 80 }, { duration: '3m', target: 80 }, { duration: '1m', target: 0 },
    ] },
    riders: { executor: 'ramping-vus', startVUs: 20, stages: [
      { duration: '2m', target: 40 }, { duration: '3m', target: 40 }, { duration: '1m', target: 0 },
    ] },
    book: { executor: 'constant-vus', vus: 10, duration: '6m' },
  },
  // Find the breaking point (about 8 min + setup): keep adding users until p95 passes 300 ms
  // or errors climb. Read the break from Grafana's per-interval p95, not the run total.
  // Aborts early if it falls over (see STRESS_ABORT below) to save Azure credit.
  stress: {
    browse: { executor: 'ramping-vus', startVUs: 0, stages: [
      { duration: '1m', target: 50 }, { duration: '2m', target: 150 }, { duration: '2m', target: 300 },
      { duration: '2m', target: 450 }, { duration: '30s', target: 450 }, { duration: '30s', target: 0 },
    ] },
    track: { executor: 'ramping-vus', startVUs: 0, stages: [
      { duration: '1m', target: 20 }, { duration: '2m', target: 60 }, { duration: '2m', target: 100 },
      { duration: '2m', target: 150 }, { duration: '30s', target: 150 }, { duration: '30s', target: 0 },
    ] },
    riders: { executor: 'ramping-vus', startVUs: 9, stages: [
      { duration: '3m', target: 30 }, { duration: '4m', target: 60 }, { duration: '30s', target: 60 }, { duration: '30s', target: 0 },
    ] },
    book: { executor: 'constant-vus', vus: 5, duration: '8m' },
  },
};

// stress only: stop the run once it has clearly broken (errors > 10% or p95 > 2 s, after 1 min).
const STRESS_ABORT = PROFILE === 'stress' ? {
  http_req_failed: ['rate<0.01', { threshold: 'rate<0.10', abortOnFail: true, delayAbortEval: '1m' }],
  http_req_duration: ['p(95)<300', { threshold: 'p(95)<2000', abortOnFail: true, delayAbortEval: '1m' }],
} : {};

const scenarios = {};
for (const [name, cfg] of Object.entries(PROFILES[PROFILE] || PROFILES.smoke)) {
  scenarios[name] = Object.assign({ exec: name, gracefulStop: '30s' }, cfg);
}

export const options = {
  scenarios,
  setupTimeout: '3m',
  thresholds: {
    http_req_duration: ['p(95)<300'],
    http_req_failed: ['rate<0.01'],
    ws_connecting: ['p(95)<500'],
    ws_event_latency: ['p(95)<250'],
    checks: ['rate>0.99'],
    ...STRESS_ABORT,
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'max'],
};

// ---------- helpers ----------

const json = (token) => ({
  headers: Object.assign({ 'Content-Type': 'application/json' }, token ? { Authorization: `Bearer ${token}` } : {}),
});
const withName = (params, name, extra) => Object.assign({}, params, { tags: { name } }, extra || {});
const pick = (arr) => arr[Math.floor(Math.random() * arr.length)];
const jitter = (v) => v + (Math.random() - 0.5) * 0.01;

function login(email) {
  for (let attempt = 0; attempt < 4; attempt++) {
    const res = http.post(`${API}/auth/login`, JSON.stringify({ email, password: PASSWORD }),
      withName(json(), 'POST /auth/login', { responseCallback: http.expectedStatuses(200, 429) }));
    if (res.status === 200) return res.json('token');
    if (res.status === 429) { // sign-in limit: wait out the minute, then retry
      const wait = Number(res.headers['Retry-After'] || 60);
      console.warn(`login ${email}: 429, waiting ${wait}s`);
      sleep(wait + 1);
      continue;
    }
    throw new Error(`login ${email} failed: ${res.status} ${res.body}`);
  }
  throw new Error(`login ${email}: still rate limited`);
}

// Points from a to b in n steps (the rider's path when the order has no route).
function line(a, b, n) {
  const pts = [];
  for (let i = 0; i <= n; i++) pts.push({ lat: a.lat + ((b.lat - a.lat) * i) / n, lng: a.lng + ((b.lng - a.lng) * i) / n });
  return pts;
}

function ping(token, p, orderId) {
  const res = http.post(`${API}/riders/me/location`, JSON.stringify({ lat: p.lat, lng: p.lng, orderId }),
    withName(json(token), 'POST /riders/me/location'));
  check(res, { 'location 2xx': (r) => r.status >= 200 && r.status < 300 });
}

function transition(token, orderId, action, extra) {
  const res = http.post(`${API}/orders/${orderId}/transition`, JSON.stringify(Object.assign({ action }, extra || {})),
    withName(json(token), 'POST /orders/{id}/transition'));
  check(res, { [`transition ${action} 200`]: (r) => r.status === 200 });
  return res.status === 200;
}

function photo(token, orderId, stage) {
  const res = http.post(`${API}/orders/${orderId}/photos/${stage}`, pick(PHOTOS), {
    headers: { 'Content-Type': 'image/jpeg', Authorization: `Bearer ${token}` },
    tags: { name: 'POST /orders/{id}/photos/{stage}' },
  });
  check(res, { [`photo ${stage} 201`]: (r) => r.status === 201 });
}

// ---------- setup: log in once, share tokens ----------

export function setup() {
  const dispatcher = login(DISPATCHER);
  const customer = login(CUSTOMER);
  const riders = []; // [{token, id}]
  for (const email of RIDERS) {
    const token = login(email);
    const me = http.get(`${API}/riders/me`, withName(json(token), 'GET /riders/me'));
    riders.push({ token, id: me.json('id') });
  }

  // Tracking IDs of parcels that are moving, so public trackers see live events.
  const res = http.get(`${API}/orders?status=assigned,picked_up,in_transit,out_for_delivery&limit=100`,
    withName(json(dispatcher), 'GET /orders'));
  const active = res.json('items') || [];
  // Prefer parcels already on the road: the riders scenario pings those, so their trackers get live events.
  const moving = active.filter((o) => o.status !== 'assigned');
  const tracking = (moving.length ? moving : active).map((o) => o.trackingId);
  if (tracking.length === 0) console.warn('no active orders: run the seed (backend/cmd/seed) first');
  console.log(`setup: ${riders.length} riders, ${tracking.length} active tracking ids, profile=${PROFILE}`);
  return { dispatcher, customer, riders, tracking };
}

// ---------- scenarios ----------

// Dispatcher browsing the dashboard and orders page.
export function browse(data) {
  const p = json(data.dispatcher);
  check(http.get(`${API}/dashboard/kpis`, withName(p, 'GET /dashboard/kpis')), { 'kpis 200': (r) => r.status === 200 });
  check(http.get(`${API}/alerts`, withName(p, 'GET /alerts')), { 'alerts 200': (r) => r.status === 200 });
  const status = pick(['booked', 'assigned,picked_up', 'in_transit,out_for_delivery', 'delivered', '']);
  const list = http.get(`${API}/orders?limit=20${status ? `&status=${status}` : ''}`, withName(p, 'GET /orders'));
  check(list, { 'orders 200': (r) => r.status === 200 });
  const items = list.status === 200 ? list.json('items') || [] : [];
  if (items.length) {
    const o = pick(items);
    check(http.get(`${API}/orders/${o.id}`, withName(p, 'GET /orders/{id}')), { 'order 200': (r) => r.status === 200 });
  }
  sleep(1 + Math.random() * 2);
}

// Public tracking page: GET /track/{id}, then hold a WebSocket open and time the live events.
export function track(data) {
  if (!data.tracking.length) { sleep(5); return; }
  const id = pick(data.tracking);
  const res = http.get(`${API}/track/${id}`, withName(json(), 'GET /track/{trackingId}'));
  check(res, { 'track 200': (r) => r.status === 200 });

  const holdMs = Number(__ENV.WS_HOLD_MS || 60000);
  const ws = new WebSocket(`${WS_URL}?trackingId=${encodeURIComponent(id)}`);
  ws.addEventListener('message', (e) => {
    try {
      const msg = JSON.parse(e.data);
      wsEvents.add(1, { type: msg.type });
      if (msg.ts) wsEventLatency.add(Date.now() - Date.parse(msg.ts), { type: msg.type });
    } catch (_) { /* ignore non-JSON frames */ }
  });
  ws.addEventListener('error', (e) => console.warn(`ws error: ${e.error}`));
  ws.addEventListener('open', () => {
    setTimeout(() => ws.close(), holdMs);
  });
}

// Riders sharing GPS: each VU plays one of the 9 riders (VU n -> rider n mod 9) and walks
// the route of that rider's current parcel, one ping every 2 s. This is what moves the map.
export function riders(data) {
  const r = data.riders[(__VU - 1) % data.riders.length];
  const p = json(r.token);
  const tasks = http.get(`${API}/riders/me/tasks`, withName(p, 'GET /riders/me/tasks'));
  check(tasks, { 'tasks 200': (res) => res.status === 200 });
  const items = tasks.status === 200 ? tasks.json('items') || [] : [];
  const moving = items.filter((o) => ['picked_up', 'in_transit', 'out_for_delivery'].includes(o.status));
  const task = pick(moving.length ? moving : items.length ? items : [null]);

  let path;
  let orderId;
  if (task) {
    orderId = task.id;
    const d = http.get(`${API}/orders/${task.id}`, withName(p, 'GET /orders/{id}'));
    const route = d.status === 200 ? d.json('route') || [] : [];
    path = route.length > 1 ? route : line(task.pickup, task.drop, 20);
  } else {
    const [, lat, lng] = pick(AREAS);
    path = line({ lat, lng }, { lat: jitter(lat), lng: jitter(lng) }, 10);
  }
  const steps = Math.min(path.length, 30);
  const stride = Math.max(1, Math.floor(path.length / steps));
  for (let i = 0; i < path.length; i += stride) {
    ping(r.token, path[i], orderId);
    sleep(2);
  }
}

// Customer books a parcel, dispatcher auto-assigns it, and the assigned rider takes it
// through the State machine with photos and the delivery OTP.
export function book(data) {
  const [fromName, fLat, fLng] = pick(AREAS);
  let to = pick(AREAS);
  while (to[0] === fromName) to = pick(AREAS);
  const body = {
    pickup: { address: `House ${Math.ceil(Math.random() * 99)}, ${fromName}`, lat: jitter(fLat), lng: jitter(fLng) },
    drop: { address: `House ${Math.ceil(Math.random() * 99)}, ${to[0]}`, lat: jitter(to[1]), lng: jitter(to[2]) },
    parcel: { weightKg: 1 + Math.round(Math.random() * 40) / 10, lengthCm: 30, widthCm: 20, heightCm: 15 },
    serviceType: pick(['standard', 'same_day', 'fragile']),
  };
  const q = http.post(`${API}/quotes`, JSON.stringify(body), withName(json(), 'POST /quotes'));
  check(q, { 'quote 200': (r) => r.status === 200 });

  const orderBody = Object.assign({}, body, {
    sender: { name: 'Ayesha Khan', phone: '03001234567' },
    recipient: { name: 'k6 Recipient', phone: '03007654321' },
    paymentType: pick(['cod', 'prepaid']),
  });
  const o = http.post(`${API}/orders`, JSON.stringify(orderBody), withName(json(data.customer), 'POST /orders'));
  if (!check(o, { 'book 201': (r) => r.status === 201 })) { sleep(2); return; }
  const { orderId, deliveryOtp } = o.json();

  // 409 = no rider available right now: expected under load, not a failure.
  const a = http.post(`${API}/orders/${orderId}/auto-assign`, JSON.stringify({ strategy: 'least_loaded' }),
    withName(json(data.dispatcher), 'POST /orders/{id}/auto-assign', { responseCallback: http.expectedStatuses(200, 409) }));
  check(a, { 'auto-assign 200/409': (r) => r.status === 200 || r.status === 409 });
  if (a.status !== 200) { sleep(2); return; }
  const rider = data.riders.find((x) => x.id === a.json('riderId'));
  if (!rider) { sleep(2); return; } // assigned to a rider k6 has no login for

  const path = line(body.pickup, body.drop, 6);
  const t = rider.token;
  sleep(1);
  if (!transition(t, orderId, 'pickup')) return;
  photo(t, orderId, 'pickup');
  if (!transition(t, orderId, 'depart')) return;
  for (let i = 0; i < 4; i++) { ping(t, path[i], orderId); sleep(2); }
  if (!transition(t, orderId, 'out_for_delivery')) return;
  for (let i = 4; i < path.length; i++) { ping(t, path[i], orderId); sleep(2); }
  photo(t, orderId, 'delivery');
  if (transition(t, orderId, 'deliver', { otp: deliveryOtp })) deliveries.add(1);
  sleep(1);
}
