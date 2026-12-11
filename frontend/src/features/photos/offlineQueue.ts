import type { PhotoStage } from '../../api/types'

/** A parcel photo taken without a connection, waiting on the phone until it can be uploaded. */
export interface PendingPhoto {
  /** `${orderId}:${stage}`: one slot per order and stage, so a newer photo replaces the queued one. */
  id: string
  orderId: string
  trackingId: string
  stage: PhotoStage
  /** Already downscaled JPEG. */
  blob: Blob
  createdAt: number
  attempts: number
  lastError: string | null
}

const DB_NAME = 'raasta-offline'
const STORE = 'pending-photos'
const CHANGED = 'raasta:photo-queue'

export const pendingId = (orderId: string, stage: PhotoStage) => `${orderId}:${stage}`

let dbPromise: Promise<IDBDatabase> | null = null

function openDb(): Promise<IDBDatabase> {
  dbPromise ??= new Promise<IDBDatabase>((resolve, reject) => {
    if (typeof indexedDB === 'undefined') return reject(new Error('IndexedDB unavailable'))
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => {
      req.result.createObjectStore(STORE, { keyPath: 'id' })
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error ?? new Error('IndexedDB open failed'))
  }).catch((e) => {
    dbPromise = null
    throw e
  })
  return dbPromise
}

async function tx<T>(mode: IDBTransactionMode, run: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await openDb()
  return new Promise<T>((resolve, reject) => {
    const t = db.transaction(STORE, mode)
    const req = run(t.objectStore(STORE))
    t.oncomplete = () => resolve(req.result)
    t.onerror = () => reject(t.error ?? new Error('IndexedDB transaction failed'))
    t.onabort = () => reject(t.error ?? new Error('IndexedDB transaction aborted'))
  })
}

function notify() {
  window.dispatchEvent(new Event(CHANGED))
}

/** Subscribe to queue changes (same tab). Returns the unsubscribe function. */
export function onQueueChange(fn: () => void): () => void {
  window.addEventListener(CHANGED, fn)
  return () => window.removeEventListener(CHANGED, fn)
}

/** Queue (or replace) the photo for this order and stage. */
export async function enqueuePhoto(input: Pick<PendingPhoto, 'orderId' | 'trackingId' | 'stage' | 'blob'>): Promise<PendingPhoto> {
  const item: PendingPhoto = {
    ...input,
    id: pendingId(input.orderId, input.stage),
    createdAt: Date.now(),
    attempts: 0,
    lastError: null,
  }
  await tx('readwrite', (s) => s.put(item))
  notify()
  return item
}

export async function listPending(): Promise<PendingPhoto[]> {
  const all = await tx<PendingPhoto[]>('readonly', (s) => s.getAll())
  return all.sort((a, b) => a.createdAt - b.createdAt)
}

export async function getPending(id: string): Promise<PendingPhoto | undefined> {
  return tx<PendingPhoto | undefined>('readonly', (s) => s.get(id))
}

export async function removePending(id: string): Promise<void> {
  await tx('readwrite', (s) => s.delete(id))
  notify()
}

/** Record a failed attempt, unless the item was replaced or removed meanwhile (compared by createdAt). */
export async function markAttempt(item: PendingPhoto, lastError: string): Promise<void> {
  const cur = await getPending(item.id)
  if (!cur || cur.createdAt !== item.createdAt) return
  await tx('readwrite', (s) => s.put({ ...cur, attempts: cur.attempts + 1, lastError }))
  notify()
}
