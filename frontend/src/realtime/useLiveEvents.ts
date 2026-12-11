import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import { keys } from '../api/queries'
import type { NotificationCreatedPayload, NotificationList, WsMessage } from '../api/types'
import { getSession } from '../auth/session'
import { todayPkt } from '../lib/pktDate'

export type LiveStatus = 'connecting' | 'open' | 'closed'

interface Options {
  /** Public tracking connection, bound to one order. */
  trackingId?: string
  /** Called for every parsed message (after query invalidation). Keep identity stable or not: a ref is used. */
  onMessage?: (msg: WsMessage) => void
  enabled?: boolean
}

export interface LiveEvents {
  status: LiveStatus
  /** Ask the server to push events for this order (staff and rider sockets). Re-sent after reconnects. */
  subscribe: (orderId: string) => void
  unsubscribe: (orderId: string) => void
}

const MIN_DELAY = 1000
const MAX_DELAY = 15000

function wsUrl(query: string): string {
  const base = (import.meta.env.VITE_API_BASE as string | undefined) ?? ''
  if (base) return `${base.replace(/^http/, 'ws')}/ws?${query}`
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${proto}//${location.host}/ws?${query}`
}

export function useLiveEvents(opts: Options = {}): LiveEvents {
  const { trackingId, enabled = true } = opts
  const qc = useQueryClient()
  const navigate = useNavigate()
  const navigateRef = useRef(navigate)
  const [status, setStatus] = useState<LiveStatus>('closed')
  const socketRef = useRef<WebSocket | null>(null)
  const subs = useRef(new Set<string>())
  const handlerRef = useRef(opts.onMessage)
  useEffect(() => {
    handlerRef.current = opts.onMessage
    navigateRef.current = navigate
  })

  const token = trackingId ? null : (getSession()?.token ?? null)
  const hasAuth = !!trackingId || !!token

  useEffect(() => {
    if (!enabled || !hasAuth) return
    let stopped = false
    let delay = MIN_DELAY
    let timer: ReturnType<typeof setTimeout> | undefined

    const query = trackingId
      ? `trackingId=${encodeURIComponent(trackingId)}`
      : `token=${encodeURIComponent(token ?? '')}`

    const connect = () => {
      setStatus('connecting')
      const ws = new WebSocket(wsUrl(query))
      socketRef.current = ws

      ws.onopen = () => {
        delay = MIN_DELAY
        setStatus('open')
        subs.current.forEach((id) => ws.send(JSON.stringify({ type: 'subscribe', orderId: id })))
      }
      ws.onmessage = (ev) => {
        let msg: WsMessage
        try {
          msg = JSON.parse(String(ev.data)) as WsMessage
        } catch {
          return
        }
        invalidateFor(msg)
        handlerRef.current?.(msg)
      }
      ws.onclose = () => {
        if (socketRef.current === ws) socketRef.current = null
        if (stopped) return
        setStatus('closed')
        timer = setTimeout(connect, delay)
        delay = Math.min(delay * 2, MAX_DELAY)
      }
      ws.onerror = () => ws.close()
    }

    // Customer-only, and the server sends it only to the addressed user's own socket.
    const onNotification = (n: NotificationCreatedPayload) => {
      if (getSession()?.user.role !== 'customer') return
      const item = { id: n.id, orderId: n.orderId, trackingId: n.trackingId, text: n.text, read: false, createdAt: n.createdAt }
      const cached = qc.getQueryData<NotificationList>(keys.notifications)
      if (cached) {
        if (!cached.items.some((x) => x.id === n.id)) {
          qc.setQueryData<NotificationList>(keys.notifications, { items: [item, ...cached.items], unread: cached.unread + 1 })
        }
      } else {
        void qc.invalidateQueries({ queryKey: keys.notifications })
      }
      toast(n.text, {
        id: n.id, // same id never stacks twice
        action: { label: 'View', onClick: () => navigateRef.current(`/track/${encodeURIComponent(n.trackingId)}`) },
      })
    }

    const invalidateFor = (msg: WsMessage) => {
      if (msg.type === 'alert.raised' || msg.type === 'alert.resolved') {
        void qc.invalidateQueries({ queryKey: ['alerts'] })
        return
      }
      if (msg.type === 'error' || msg.type === 'rider.location') return
      if (msg.type === 'notification.created') {
        onNotification(msg.payload)
        return
      }
      if (msg.type === 'rider.photo_updated') {
        void qc.invalidateQueries({ queryKey: keys.riders })
        void qc.invalidateQueries({ queryKey: keys.riderPhoto(msg.payload.riderId) })
        return
      }
      if (msg.type === 'rider.areas_changed') {
        void qc.invalidateQueries({ queryKey: keys.riders })
        void qc.invalidateQueries({ queryKey: keys.areas })
        return
      }
      if (msg.type === 'order.photo_added') {
        const id = msg.payload.orderId
        void qc.invalidateQueries({ queryKey: keys.order(id) })
        void qc.invalidateQueries({ queryKey: keys.myTasks })
        if (trackingId) void qc.invalidateQueries({ queryKey: keys.track(trackingId) })
        return
      }
      // order.created | order.assigned | order.status_changed | order.eta_changed
      const orderId = msg.payload.orderId
      void qc.invalidateQueries({ queryKey: keys.order(orderId) })
      void qc.invalidateQueries({ queryKey: keys.myTasks })
      void qc.invalidateQueries({ queryKey: ['orders'] })
      void qc.invalidateQueries({ queryKey: ['kpis'] })
      void qc.invalidateQueries({ queryKey: keys.areas }) // waiting / active counts per area
      // The daily report is cut from status events: only a status change moves it, and only today's page.
      if (msg.type === 'order.status_changed') void qc.invalidateQueries({ queryKey: keys.dailyReport(todayPkt()) })
      if (msg.type !== 'order.eta_changed') void qc.invalidateQueries({ queryKey: keys.riders })
      if (trackingId) void qc.invalidateQueries({ queryKey: keys.track(trackingId) })
    }

    connect()
    return () => {
      stopped = true
      if (timer) clearTimeout(timer)
      socketRef.current?.close()
      socketRef.current = null
      setStatus('closed')
    }
  }, [enabled, hasAuth, trackingId, token, qc])

  const send = (type: 'subscribe' | 'unsubscribe', orderId: string) => {
    const ws = socketRef.current
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type, orderId }))
  }
  const subscribe = useCallback((orderId: string) => {
    subs.current.add(orderId)
    send('subscribe', orderId)
  }, [])
  const unsubscribe = useCallback((orderId: string) => {
    subs.current.delete(orderId)
    send('unsubscribe', orderId)
  }, [])

  return { status, subscribe, unsubscribe }
}
