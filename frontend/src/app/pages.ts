import type { Role } from '../api/types'

/**
 * One loader per route-level page. `React.lazy` (App.tsx) and the prefetch helpers below share
 * these functions, so a hover/focus prefetch warms exactly the chunk that the click will need
 * (the browser and the bundler both dedupe a repeated import()).
 */
export const pages = {
  login: () => import('../features/login/LoginPage'),
  register: () => import('../features/customer/RegisterPage'),
  track: () => import('../features/tracking/TrackPage'),
  dispatch: () => import('../features/dispatch/DispatchPage'),
  orders: () => import('../features/dispatch/OrdersPage'),
  riders: () => import('../features/admin/AdminPage'),
  riderDetail: () => import('../features/admin/RiderDetailPage'),
  areas: () => import('../features/areas/AreasPage'),
  reports: () => import('../features/reports/ReportsPage'),
  book: () => import('../features/customer/BookPage'),
  myParcels: () => import('../features/customer/MyParcelsPage'),
  riderShell: () => import('../features/rider/RiderShell'),
  riderTasks: () => import('../features/rider/TasksPage'),
  riderTask: () => import('../features/rider/TaskPage'),
  riderHistory: () => import('../features/rider/HistoryPage'),
  riderProfile: () => import('../features/rider/ProfilePage'),
} as const

type PageKey = keyof typeof pages

const byPath: Record<string, PageKey> = {
  '/dispatch': 'dispatch',
  '/dispatch/orders': 'orders',
  '/riders': 'riders',
  '/areas': 'areas',
  '/reports': 'reports',
  '/book': 'book',
  '/my': 'myParcels',
  '/track': 'track',
  '/rider': 'riderTasks',
  '/rider/history': 'riderHistory',
  '/rider/profile': 'riderProfile',
}

/** The page a signed-in user of this role lands on first (matches app/home.ts). */
const landing: Record<Role, PageKey[]> = {
  admin: ['dispatch'],
  dispatcher: ['dispatch'],
  customer: ['myParcels'],
  rider: ['riderShell', 'riderTasks'],
}

const warmed = new Set<PageKey>()

function warm(key: PageKey | undefined) {
  if (!key || warmed.has(key)) return
  warmed.add(key)
  // A failed prefetch (offline) must not stick: allow a retry on the next hover.
  pages[key]().catch(() => warmed.delete(key))
}

/** Warm the chunk for a nav target (hover / focus on a link). Unknown paths are ignored. */
export const prefetchPath = (path: string) => warm(byPath[path])

/** Warm the rider detail page (hover on a rider link). */
export const prefetchRiderDetail = () => warm('riderDetail')

/** Warm the page this role lands on; called right after a successful sign-in. */
export const prefetchLanding = (role: Role) => landing[role].forEach(warm)

/** Warm the rider task page (pointerdown / hover on a task card). */
export const prefetchRiderTask = () => warm('riderTask')

/** Warm the other rider tabs once the shell is idle, so switching tabs never waits for a chunk. */
export const prefetchRiderTabs = () => (['riderHistory', 'riderProfile', 'riderTask'] as const).forEach(warm)
