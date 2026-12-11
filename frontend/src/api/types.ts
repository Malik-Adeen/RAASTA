// Mirrors backend/internal/http/dto.go, internal/order, internal/events/payloads.go.
// Timestamps are RFC3339 strings.

export type Status =
  | 'booked'
  | 'at_hub'
  | 'assigned'
  | 'picked_up'
  | 'in_transit'
  | 'out_for_delivery'
  | 'delivered'
  | 'failed'
  | 'rescheduled'
  | 'returned_to_sender'
  | 'cancelled'

export type Action =
  | 'receive_at_hub'
  | 'pickup'
  | 'depart'
  | 'out_for_delivery'
  | 'deliver'
  | 'fail'
  | 'reschedule'
  | 'return'
  | 'cancel'

export type ServiceType = 'standard' | 'same_day' | 'fragile'
export type PaymentType = 'cod' | 'prepaid'
export type Role = 'customer' | 'dispatcher' | 'rider' | 'admin'

export interface Point {
  lat: number
  lng: number
}

export interface Location extends Point {
  address: string
}

export interface Contact {
  name: string
  phone: string
}

export interface ParcelSpec {
  weightKg: number
  lengthCm: number
  widthCm: number
  heightCm: number
}

export type PhotoStage = 'pickup' | 'delivery'

export interface ParcelPhoto {
  stage: PhotoStage
  takenAt: string
  url: string
}

/** orderDTO: list item and the base of order detail. The delivery OTP is never included. */
export interface Order {
  id: string
  trackingId: string
  customerId: string
  sender: Contact
  recipient: Contact
  pickup: Location
  drop: Location
  parcel: ParcelSpec
  serviceType: ServiceType
  paymentType: PaymentType
  pricePkr: number
  zone: string
  hubId: string | null
  riderId: string | null
  status: Status
  etaAt: string | null
  createdAt: string
  updatedAt: string
  /** Detail and rider tasks only. */
  photos?: ParcelPhoto[]
  /** GET /orders/{id} only, and only for the customer who owns the order. */
  deliveryOtp?: string
}

export interface TimelineEntry {
  type: string
  from?: string
  to?: string
  payload?: unknown
  at: string
}

/** GET /orders/{id} */
export interface OrderDetail extends Order {
  timeline: TimelineEntry[]
  route: Point[]
}

export interface OrderList {
  items: Order[]
  total: number
  limit: number
  offset: number
}

/** GET /track/{trackingId}: public, no OTP or phone numbers. */
export interface TrackView {
  trackingId: string
  orderId: string
  status: Status
  serviceType: ServiceType
  pickup: Point
  drop: Point
  pickupArea: string
  dropArea: string
  parcel: ParcelSpec
  etaAt?: string
  route: Point[]
  timeline: TimelineEntry[]
  photos?: ParcelPhoto[]
  /** Only while the parcel is with the rider (assigned .. out_for_delivery). */
  rider?: TrackRider
}

/** Public rider block of /track: first name only, never phone or email. */
export interface TrackRider {
  name: string
  vehicle: string
  hasPhoto: boolean
}

/** Today's counters of the signed-in rider (Asia/Karachi day), from GET /riders/me. */
export interface RiderDayStats {
  deliveredCount: number
  failedCount: number
  codCollectedPkr: number
  activeCount: number
}

export interface Rider {
  id: string
  name: string
  phone: string
  vehicle: string // bike | van
  zone: string // home area (base); always one of `areas`
  areas: string[] // every area the rider covers, home included
  active: boolean
  lastLat?: number
  lastLng?: number
  lastSeenAt?: string
  load: number
  hasPhoto: boolean
}

export interface NewRiderInput {
  name: string
  email: string
  phone: string
  password: string
  vehicle: string
  zone: string
  /** Optional; the home zone is always added. */
  areas?: string[]
}

export interface AreaRider {
  id: string
  name: string
  hasPhoto: boolean
}

/** One row of GET /areas: a gazetteer area and who covers it. */
export interface AreaCoverage {
  name: string
  center: Point
  /** Active riders whose areas include this one. */
  riders: AreaRider[]
  /** booked / at_hub / rescheduled with no rider. */
  waitingOrders: number
  activeOrders: number
}

export type LiveStatus = 'free' | 'busy' | 'offline'

export interface RiderTask {
  orderId: string
  trackingId: string
  status: string
  dropArea: string
}

/** GET /riders/me: the rider's own profile plus today's stats. */
export interface RiderProfile extends Rider {
  today: RiderDayStats
}

/** One row of GET /riders/live: an active rider with position, state and tasks. */
export interface LiveRider {
  id: string
  name: string
  vehicle: string
  zone: string
  areas: string[]
  hasPhoto: boolean
  lastLat?: number
  lastLng?: number
  lastSeenAt?: string
  status: LiveStatus
  currentTask: RiderTask | null
  assignedTasks: RiderTask[]
}

export type AlertKind = 'failed' | 'unassigned' | 'delayed' | 'returned'

export interface Alert {
  id: string
  orderId: string
  kind: AlertKind
  message: string
  resolved: boolean
  createdAt: string
}

export interface KpiDelta {
  total: number
  pending: number
  inTransit: number
  delivered: number
  failed: number
}

export interface Kpis extends KpiDelta {
  delta: KpiDelta
}

export interface Hub {
  id: string
  name: string
  lat: number
  lng: number
}

export interface AuthUser {
  id: string
  name: string
  email: string
  phone?: string
  role: Role
  createdAt: string
}

export interface LoginResponse {
  user: AuthUser
  token: string
}

export interface TransitionInput {
  action: Action
  reason?: string
  otp?: string
  hubId?: string
}

// ---- WebSocket ----

export interface OrderSummaryPayload {
  orderId: string
  trackingId: string
  status: string
  serviceType: string
  pricePkr: number
  zone: string
  pickupAddress: string
  dropAddress: string
  pickupLat: number
  pickupLng: number
  dropLat: number
  dropLng: number
  createdAt: string
}

export interface AssignedPayload {
  orderId: string
  riderId: string
  strategy: string
}

export interface StatusChangedPayload {
  orderId: string
  from: string
  to: string
  reason?: string
}

export interface LocationPayload {
  riderId: string
  orderId?: string
  lat: number
  lng: number
}

export interface PhotoAddedPayload {
  orderId: string
  stage: PhotoStage
  takenAt: string
}

export interface RiderPhotoPayload {
  riderId: string
}

export interface RiderAreasPayload {
  riderId: string
  areas: string[]
}

export interface EtaPayload {
  orderId: string
  etaAt: string
}

export interface AlertPayload {
  alertId: string
  orderId?: string
  kind: AlertKind
  message: string
  createdAt: string
}

export interface AlertResolvedPayload {
  alertId: string
  orderId?: string
  kind: AlertKind
  reason: 'auto' | 'dismissed'
}

/** One in-app notification (GET /notifications). */
export interface NotificationItem {
  id: string
  orderId: string
  trackingId: string
  text: string
  read: boolean
  createdAt: string
}

export interface NotificationList {
  items: NotificationItem[]
  unread: number
}

/** WebSocket notification.created; delivered only to the addressed user's own socket. */
export interface NotificationCreatedPayload {
  id: string
  userId: string
  orderId: string
  trackingId: string
  text: string
  createdAt: string
  status: string
}

interface WsBase<T extends string, P> {
  type: T
  payload: P
  ts: string
}

export type WsMessage =
  | WsBase<'order.created', OrderSummaryPayload>
  | WsBase<'order.assigned', AssignedPayload>
  | WsBase<'order.status_changed', StatusChangedPayload>
  | WsBase<'rider.location', LocationPayload>
  | WsBase<'order.eta_changed', EtaPayload>
  | WsBase<'order.photo_added', PhotoAddedPayload>
  | WsBase<'rider.photo_updated', RiderPhotoPayload>
  | WsBase<'rider.areas_changed', RiderAreasPayload>
  | WsBase<'alert.raised', AlertPayload>
  | WsBase<'alert.resolved', AlertResolvedPayload>
  | WsBase<'notification.created', NotificationCreatedPayload>
  | WsBase<'error', { message: string }>

// ---- daily report (GET /reports/daily) ----

export interface DailyTotals {
  booked: number
  delivered: number
  failed: number
  cancelled: number
  returned: number
  codCollectedPkr: number
  /** Pickup to delivery, for orders delivered that day; null when none were. */
  avgDeliveryMinutes: number | null
}

export interface DailyRider {
  riderId: string
  name: string
  hasPhoto: boolean
  delivered: number
  failed: number
  codCollectedPkr: number
  avgDeliveryMinutes: number | null
  activeNow: number
}

export interface DailyReport {
  date: string // YYYY-MM-DD, Asia/Karachi
  totals: DailyTotals
  perRider: DailyRider[]
  failureReasons: { reason: string; count: number }[]
  byHour: number[] // 24 delivery counts, local hour 0..23
  byArea: { area: string; delivered: number; failed: number }[]
}
