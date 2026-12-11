import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { ApiError } from '../../api/client'
import { keys } from '../../api/queries'
import type { PhotoStage } from '../../api/types'
import { getSession } from '../../auth/session'
import { uploadPhoto } from './api'
import { listPending, markAttempt, onQueueChange, pendingId, removePending, type PendingPhoto } from './offlineQueue'

const POLL_MS = 30_000
const MAX_BACKOFF_MS = 5 * 60_000

function subscribeOnline(cb: () => void) {
  window.addEventListener('online', cb)
  window.addEventListener('offline', cb)
  return () => {
    window.removeEventListener('online', cb)
    window.removeEventListener('offline', cb)
  }
}

/** `navigator.onLine`, live. False only when the browser knows there is no network. */
export function useOnline(): boolean {
  return useSyncExternalStore(subscribeOnline, () => navigator.onLine, () => true)
}

/** The queued photos, kept in sync with IndexedDB (empty when storage is unavailable). */
export function usePendingPhotos(): PendingPhoto[] {
  const [items, setItems] = useState<PendingPhoto[]>([])
  useEffect(() => {
    let alive = true
    const load = () => {
      listPending().then(
        (l) => alive && setItems(l),
        () => alive && setItems([]),
      )
    }
    load()
    const off = onQueueChange(load)
    return () => {
      alive = false
      off()
    }
  }, [])
  return items
}

/** The queued photo for one slot, with a local thumbnail URL (revoked on change / unmount). */
export function usePendingPhoto(orderId: string, stage: PhotoStage): { item: PendingPhoto | null; url: string | null } {
  const all = usePendingPhotos()
  const id = pendingId(orderId, stage)
  const item = all.find((p) => p.id === id) ?? null
  const [url, setUrl] = useState<string | null>(null)
  const created = item?.createdAt
  useEffect(() => {
    if (!item) {
      setUrl(null)
      return
    }
    const u = URL.createObjectURL(item.blob)
    setUrl(u)
    return () => URL.revokeObjectURL(u)
    // Rebuild only when the queued photo itself changes, not on every attempt counter bump.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [created, id])
  return { item, url: item ? url : null }
}

const retryable = (e: unknown) => !(e instanceof ApiError) || e.status === 0 || e.status === 408 || e.status === 429 || e.status >= 500

/**
 * Mount once (RiderShell). Flushes the queue sequentially on app start, on the `online` event, every 30 s
 * while items remain, and on demand (`flush`). Server 4xx answers are final (the photo is dropped with a
 * toast); network errors stop the run without counting; other failures back off per item.
 */
export function useOfflineQueue() {
  const qc = useQueryClient()
  const items = usePendingPhotos()
  const online = useOnline()
  const [flushing, setFlushing] = useState(false)
  const busy = useRef(false)
  const nextTry = useRef(new Map<string, number>())

  const flush = useCallback(async () => {
    if (busy.current || !navigator.onLine || !getSession()) return
    busy.current = true
    setFlushing(true)
    try {
      const list = await listPending().catch(() => [] as PendingPhoto[])
      for (const item of list) {
        if ((nextTry.current.get(item.id) ?? 0) > Date.now()) continue
        try {
          await uploadPhoto(item.orderId, item.stage, item.blob)
        } catch (e) {
          const msg = e instanceof Error ? e.message : 'Upload failed'
          if (e instanceof ApiError && e.status === 0) break // still offline: try again later
          if (e instanceof ApiError && e.status === 401) break // signed out: keep the photo
          if (retryable(e)) {
            await markAttempt(item, msg).catch(() => {})
            nextTry.current.set(item.id, Date.now() + Math.min(MAX_BACKOFF_MS, 5000 * 2 ** item.attempts))
            continue
          }
          await removePending(item.id).catch(() => {})
          toast.error(`Photo for ${item.trackingId} was not accepted: ${msg}`)
          continue
        }
        await removePending(item.id).catch(() => {})
        nextTry.current.delete(item.id)
        toast.success(`Photo for ${item.trackingId} uploaded`)
        void qc.invalidateQueries({ queryKey: keys.myTasks })
        void qc.invalidateQueries({ queryKey: keys.order(item.orderId) })
        void qc.invalidateQueries({ queryKey: keys.track(item.trackingId) })
      }
    } finally {
      busy.current = false
      setFlushing(false)
    }
  }, [qc])

  // App start and coming back online.
  useEffect(() => {
    if (online) void flush()
  }, [online, flush])

  // Every 30 s while anything is waiting.
  const count = items.length
  useEffect(() => {
    if (count === 0) return
    const t = window.setInterval(() => void flush(), POLL_MS)
    return () => window.clearInterval(t)
  }, [count, flush])

  // A manual flush ignores backoff.
  const flushNow = useCallback(() => {
    nextTry.current.clear()
    void flush()
  }, [flush])

  return { pending: count, flushing, online, flushNow }
}
